package core

type SearchResults struct {
	Result []SearchResultUnit
	Total  int
}

type SearchResultUnit struct {
	ID  int
	URL string
}

type Index struct {
	Items []IndexItem
}

type IndexItem struct {
	ComicsID int    `db:"comics_id"`
	Word     string `db:"word"`
}

type UpdateMessage struct {
}
