// Package product implements the product resource: model, validation,
// persistence and HTTP endpoints.
package product

import (
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	minNameLength = 3
	maxNameLength = 255
	maxPrice      = 9_999_999_999.99 // upper bound of NUMERIC(12, 2)
)

var ErrNotFound = errors.New("product not found")

// ValidationError describes invalid client input. Its text is safe to return
// to the client.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Quantity    int32     `json:"quantity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Input is the request body for create and update. Price and Quantity are
// pointers so that a missing field can be told apart from an explicit zero.
type Input struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       *float64 `json:"price"`
	Quantity    *int32   `json:"quantity"`
}

// isText reports whether PostgreSQL can store s as text: valid UTF-8 without
// NUL characters.
func isText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// toProduct normalizes and validates the input.
func (in Input) toProduct() (Product, error) {
	name := strings.TrimSpace(in.Name)
	nameLength := utf8.RuneCountInString(name)

	switch {
	case name == "":
		return Product{}, ValidationError("name is required")
	case nameLength < minNameLength:
		return Product{}, ValidationError("name must be at least 3 characters")
	case nameLength > maxNameLength:
		return Product{}, ValidationError("name must be at most 255 characters")
	case !isText(name):
		return Product{}, ValidationError("name contains invalid characters")
	case !isText(in.Description):
		return Product{}, ValidationError("description contains invalid characters")
	case in.Price == nil:
		return Product{}, ValidationError("price is required")
	case *in.Price <= 0:
		return Product{}, ValidationError("price must be greater than 0")
	case *in.Price > maxPrice:
		return Product{}, ValidationError("price is too large")
	case math.Round(*in.Price*100)/100 != *in.Price:
		return Product{}, ValidationError("price must have at most 2 decimal places")
	case in.Quantity == nil:
		return Product{}, ValidationError("quantity is required")
	case *in.Quantity < 0:
		return Product{}, ValidationError("quantity must be greater than or equal to 0")
	}

	return Product{
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		Price:       *in.Price,
		Quantity:    *in.Quantity,
	}, nil
}
