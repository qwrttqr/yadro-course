package core

import (
	"context"
)

type DB interface {
	SearchByWords(context.Context, []string, int) (SearchResults, error)
	SearchByIndex(context.Context, []int, int) (SearchResults, error)
	GetIndex(context.Context) (Index, error)
}
