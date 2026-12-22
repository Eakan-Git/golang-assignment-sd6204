// Package pagination provides limit/offset paging for list endpoints.
package pagination

import (
	"errors"
	"net/url"
	"strconv"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

var (
	ErrInvalidLimit  = errors.New("limit must be between 1 and 100")
	ErrInvalidOffset = errors.New("offset must be greater than or equal to 0")
)

// Params selects one page of a list.
type Params struct {
	Limit  int
	Offset int
}

// Page is the response body of a paginated list.
type Page[T any] struct {
	Items  []T   `json:"items"`
	Total  int64 `json:"total"` // number of matches across all pages
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

// Parse reads limit and offset from a query string, applying defaults to
// missing values. Its errors are safe to return to the client.
func Parse(query url.Values) (Params, error) {
	params := Params{Limit: defaultLimit}

	if raw := query.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > maxLimit {
			return Params{}, ErrInvalidLimit
		}
		params.Limit = limit
	}
	if raw := query.Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return Params{}, ErrInvalidOffset
		}
		params.Offset = offset
	}
	return params, nil
}

// NewPage wraps the items selected by params. Nil items are encoded as [].
func NewPage[T any](items []T, total int64, params Params) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Total: total, Limit: params.Limit, Offset: params.Offset}
}
