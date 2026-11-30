package core

import "context"

type DB interface {
	Search(context.Context, []string, int) (SearchResults, error)
}
