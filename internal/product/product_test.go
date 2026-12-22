package product

import (
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestInputToProduct(t *testing.T) {
	tests := []struct {
		name    string
		input   Input
		wantErr string
	}{
		{"valid", Input{Name: "Desk Lamp", Price: ptr(19.99), Quantity: ptr[int32](5)}, ""},
		{"zero quantity", Input{Name: "Desk Lamp", Price: ptr(19.99), Quantity: ptr[int32](0)}, ""},
		{"largest price", Input{Name: "Desk Lamp", Price: ptr(maxPrice), Quantity: ptr[int32](5)}, ""},
		{"multibyte name", Input{Name: "Đèn", Price: ptr(19.99), Quantity: ptr[int32](5)}, ""},
		{"blank name", Input{Name: "  ", Price: ptr(19.99), Quantity: ptr[int32](5)}, "name is required"},
		{"short name", Input{Name: "ab", Price: ptr(19.99), Quantity: ptr[int32](5)}, "name must be at least 3 characters"},
		{"long name", Input{Name: strings.Repeat("a", 256), Price: ptr(19.99), Quantity: ptr[int32](5)}, "name must be at most 255 characters"},
		{"NUL in name", Input{Name: "Desk\x00Lamp", Price: ptr(19.99), Quantity: ptr[int32](5)}, "name contains invalid characters"},
		{"NUL in description", Input{Name: "Desk Lamp", Description: "\x00", Price: ptr(19.99), Quantity: ptr[int32](5)}, "description contains invalid characters"},
		{"missing price", Input{Name: "Desk Lamp", Quantity: ptr[int32](5)}, "price is required"},
		{"zero price", Input{Name: "Desk Lamp", Price: ptr(0.0), Quantity: ptr[int32](5)}, "price must be greater than 0"},
		{"price too large", Input{Name: "Desk Lamp", Price: ptr(1e10), Quantity: ptr[int32](5)}, "price is too large"},
		{"price with 3 decimals", Input{Name: "Desk Lamp", Price: ptr(0.001), Quantity: ptr[int32](5)}, "price must have at most 2 decimal places"},
		{"missing quantity", Input{Name: "Desk Lamp", Price: ptr(19.99)}, "quantity is required"},
		{"negative quantity", Input{Name: "Desk Lamp", Price: ptr(19.99), Quantity: ptr[int32](-1)}, "quantity must be greater than or equal to 0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.input.toProduct()
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tt.wantErr {
				t.Errorf("error = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

func TestInputToProductTrimsText(t *testing.T) {
	p, err := Input{Name: " Desk Lamp ", Description: " LED ", Price: ptr(19.99), Quantity: ptr[int32](5)}.toProduct()
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Desk Lamp" || p.Description != "LED" {
		t.Errorf("got name %q, description %q", p.Name, p.Description)
	}
}
