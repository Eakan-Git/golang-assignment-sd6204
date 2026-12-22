package product

import (
	"context"
	"strings"

	"github.com/Eakan-Git/golang-assignment-sd6204/internal/pagination"
)

// Store is the persistence the service needs. Methods return ErrNotFound when
// the product does not exist.
type Store interface {
	Create(ctx context.Context, p Product) (Product, error)
	// List returns one page of matches and the total number of matches.
	List(ctx context.Context, keyword string, page pagination.Params) ([]Product, int64, error)
	Get(ctx context.Context, id int64) (Product, error)
	Update(ctx context.Context, p Product) (Product, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, in Input) (Product, error) {
	p, err := in.toProduct()
	if err != nil {
		return Product{}, err
	}
	return s.store.Create(ctx, p)
}

func (s *Service) List(ctx context.Context, keyword string, page pagination.Params) ([]Product, int64, error) {
	if !isText(keyword) {
		return nil, 0, ValidationError("keyword contains invalid characters")
	}
	return s.store.List(ctx, strings.TrimSpace(keyword), page)
}

func (s *Service) Get(ctx context.Context, id int64) (Product, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, in Input) (Product, error) {
	p, err := in.toProduct()
	if err != nil {
		return Product{}, err
	}
	p.ID = id
	return s.store.Update(ctx, p)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.store.Delete(ctx, id)
}
