package core

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/kljensen/snowball/english"
)

type SearchService struct {
	logger  *slog.Logger
	index   map[string][]int
	indexMu sync.RWMutex
	db      DB
}

func NewSearchService(db DB, log *slog.Logger) *SearchService {
	return &SearchService{db: db, logger: log}
}

func (s *SearchService) SearchWords(ctx context.Context, phrase string, limit int) (SearchResults, error) {
	words := s.Normalize(phrase)
	if phrase == "" {
		return SearchResults{}, ErrBadArguments
	}
	res, err := s.db.SearchByWords(ctx, words, limit)
	if err != nil {
		s.logger.Error("error searching in DB", "error", err)
		return SearchResults{}, err
	}
	return res, nil
}

func (s *SearchService) BuildIndex(ctx context.Context) error {
	indexItems, err := s.db.GetIndex(ctx)
	if err != nil {
		return fmt.Errorf("load index from db: %w", err)
	}

	next := make(map[string][]int)
	for _, item := range indexItems.Items {
		next[item.Word] = append(next[item.Word], item.ComicsID)
	}

	s.indexMu.Lock()
	s.index = next
	s.indexMu.Unlock()
	return nil
}

func (s *SearchService) SearchIndex(ctx context.Context, phrase string, limit int) (SearchResults, error) {
	s.indexMu.RLock()
	index := s.index
	s.indexMu.RUnlock()
	scores := make(map[int]int)
	for _, word := range s.Normalize(phrase) {
		for _, id := range index[word] {
			scores[id]++
		}
	}
	ids := slices.SortedFunc(maps.Keys(scores), func(a, b int) int {
		if order := cmp.Compare(scores[b], scores[a]); order != 0 {
			return order
		}
		return cmp.Compare(a, b)
	})
	res, err := s.db.SearchByIndex(ctx, ids, limit)
	if err != nil {
		s.logger.Error("error searching comices by ids", "error", err)
		return SearchResults{}, err
	}
	return res, nil
}

func (p *SearchService) Normalize(input string) []string {
	tokens := strings.FieldsFunc(strings.ToLower(input), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	seen := make(map[string]struct{})
	var words []string
	for _, token := range tokens {
		if english.IsStopWord(token) {
			continue
		}

		stem := english.Stem(token, false)

		if _, exists := seen[stem]; exists {
			continue
		}

		seen[stem] = struct{}{}

		words = append(words, stem)
	}
	return words
}
