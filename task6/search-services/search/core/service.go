package core

import (
	"context"
	"log/slog"
	"strings"
	"unicode"

	"github.com/kljensen/snowball/english"
)

type SearchService struct {
	logger *slog.Logger
	db     DB
}

func NewSearchService(db DB, log *slog.Logger) *SearchService {
	return &SearchService{db: db, logger: log}
}

func (s *SearchService) Search(ctx context.Context, phrase string, limit int) (SearchResults, error) {
	words := s.Normalize(phrase)
	if phrase == "" {
		return SearchResults{}, ErrBadArguments
	}
	res, err := s.db.Search(ctx, words, limit)
	if err != nil {
		s.logger.Error("error searching in DB", "error", err)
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
