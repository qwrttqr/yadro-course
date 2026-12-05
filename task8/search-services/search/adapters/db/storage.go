package db

import (
	"context"
	"fmt"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"yadro.com/course/search/core"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

func New(log *slog.Logger, address string) (*DB, error) {

	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) SearchByWords(ctx context.Context, words []string, limit int) (core.SearchResults, error) {
	const query = `
		   SELECT c.id, c.url
		   FROM comics AS c 
		   JOIN words AS w ON c.id = w.comics_id 
		   WHERE w.word = ANY($1::text[])
		   GROUP BY c.id, c.url
		   ORDER BY COUNT(DISTINCT w.word) DESC, c.id ASC
		   LIMIT $2
		`
	results := make([]core.SearchResultUnit, 0)
	if err := db.conn.SelectContext(ctx, &results, query, words, limit); err != nil {
		return core.SearchResults{}, fmt.Errorf("search comics: %w", err)
	}
	return core.SearchResults{Result: results, Total: len(results)}, nil
}

func (db *DB) SearchByIndex(ctx context.Context, ids []int, limit int) (core.SearchResults, error) {
	const query = `
		   SELECT c.id, c.url
		   FROM unnest($1::integer[]) WITH ORDINALITY AS ranked(id, position)
		   JOIN comics AS c ON c.id = ranked.id
		   ORDER BY ranked.position
		   LIMIT $2
		`
	results := make([]core.SearchResultUnit, 0, len(ids))
	if err := db.conn.SelectContext(ctx, &results, query, ids, limit); err != nil {
		return core.SearchResults{}, fmt.Errorf("load ranked comics: %w", err)
	}
	return core.SearchResults{Result: results, Total: len(results)}, nil
}

func (db *DB) GetIndex(ctx context.Context) (core.Index, error) {
	const query = `
		   SELECT w.comics_id, w.word
		   FROM words as w
			`
	var items []core.IndexItem
	if err := db.conn.SelectContext(ctx, &items, query); err != nil {
		return core.Index{}, fmt.Errorf("load index items: %w", err)
	}
	return core.Index{Items: items}, nil
}
