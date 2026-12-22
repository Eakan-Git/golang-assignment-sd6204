package product

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Eakan-Git/golang-assignment-sd6204/internal/pagination"
)

// stubStore returns a fixed result from every method.
type stubStore struct {
	product Product
	err     error
}

func (s stubStore) Create(context.Context, Product) (Product, error) { return s.product, s.err }
func (s stubStore) List(context.Context, string, pagination.Params) ([]Product, int64, error) {
	return []Product{s.product}, 41, s.err
}
func (s stubStore) Get(context.Context, int64) (Product, error)      { return s.product, s.err }
func (s stubStore) Update(context.Context, Product) (Product, error) { return s.product, s.err }
func (s stubStore) Delete(context.Context, int64) error              { return s.err }

func TestHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const validBody = `{"name":"Desk Lamp","price":19.99,"quantity":5}`
	found := stubStore{product: Product{ID: 1, Name: "Desk Lamp"}}
	missing := stubStore{err: ErrNotFound}
	broken := stubStore{err: errors.New("connection refused")}

	tests := []struct {
		name       string
		store      stubStore
		method     string
		path       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"create", found, http.MethodPost, "/products", validBody, http.StatusCreated, `"name":"Desk Lamp"`},
		{"create with malformed json", found, http.MethodPost, "/products", `{"name":`, http.StatusBadRequest, "invalid request body"},
		{"create with quantity overflow", found, http.MethodPost, "/products", `{"name":"Desk Lamp","price":1,"quantity":3000000000}`, http.StatusBadRequest, "invalid request body"},
		{"create with oversized body", found, http.MethodPost, "/products", `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, http.StatusBadRequest, "invalid request body"},
		{"create with invalid input", found, http.MethodPost, "/products", `{}`, http.StatusBadRequest, "name is required"},
		{"create with broken store", broken, http.MethodPost, "/products", validBody, http.StatusInternalServerError, `{"message":"internal server error"}`},
		{"list", found, http.MethodGet, "/products?limit=1&offset=40", "", http.StatusOK, `"total":41,"limit":1,"offset":40`},
		{"list with invalid limit", found, http.MethodGet, "/products?limit=101", "", http.StatusBadRequest, "limit must be between 1 and 100"},
		{"list with invalid keyword", found, http.MethodGet, "/products?keyword=%ff", "", http.StatusBadRequest, "keyword contains invalid characters"},
		{"get", found, http.MethodGet, "/products/1", "", http.StatusOK, `"id":1`},
		{"get with invalid id", found, http.MethodGet, "/products/abc", "", http.StatusBadRequest, "invalid product id"},
		{"get missing", missing, http.MethodGet, "/products/9", "", http.StatusNotFound, "product not found"},
		{"update", found, http.MethodPut, "/products/1", validBody, http.StatusOK, `"id":1`},
		{"update missing", missing, http.MethodPut, "/products/9", validBody, http.StatusNotFound, "product not found"},
		{"delete", found, http.MethodDelete, "/products/1", "", http.StatusOK, "product deleted successfully"},
		{"delete missing", missing, http.MethodDelete, "/products/9", "", http.StatusNotFound, "product not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			NewHandler(NewService(tt.store)).Register(router.Group("/products"))

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("body = %s, want it to contain %s", rec.Body, tt.wantBody)
			}
		})
	}
}
