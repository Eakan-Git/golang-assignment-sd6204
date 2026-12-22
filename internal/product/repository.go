package product

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Eakan-Git/golang-assignment-sd6204/internal/pagination"
)

const columns = `id, name, description, price::float8, quantity, created_at, updated_at`

// likeEscaper makes user input match literally inside a LIKE pattern.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Repository is the PostgreSQL implementation of Store.
type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, p Product) (Product, error) {
	const query = `
		INSERT INTO products (name, description, price, quantity)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + columns

	created, err := scan(r.db.QueryRow(ctx, query, p.Name, p.Description, p.Price, p.Quantity))
	if err != nil {
		return Product{}, fmt.Errorf("insert product: %w", err)
	}
	return created, nil
}

func (r *Repository) List(ctx context.Context, keyword string, page pagination.Params) ([]Product, int64, error) {
	const (
		filter     = ` FROM products WHERE name ILIKE $1 OR description ILIKE $1`
		countQuery = `SELECT count(*)` + filter
		pageQuery  = `SELECT ` + columns + filter + ` ORDER BY id LIMIT $2 OFFSET $3`
	)
	pattern := "%" + likeEscaper.Replace(keyword) + "%"

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, pattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	rows, err := r.db.Query(ctx, pageQuery, pattern, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	products, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Product, error) {
		return scan(row)
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}
	return products, total, nil
}

func (r *Repository) Get(ctx context.Context, id int64) (Product, error) {
	const query = `SELECT ` + columns + ` FROM products WHERE id = $1`

	p, err := scan(r.db.QueryRow(ctx, query, id))
	if err != nil {
		return Product{}, fmt.Errorf("get product %d: %w", id, err)
	}
	return p, nil
}

func (r *Repository) Update(ctx context.Context, p Product) (Product, error) {
	const query = `
		UPDATE products
		SET name = $2, description = $3, price = $4, quantity = $5, updated_at = now()
		WHERE id = $1
		RETURNING ` + columns

	updated, err := scan(r.db.QueryRow(ctx, query, p.ID, p.Name, p.Description, p.Price, p.Quantity))
	if err != nil {
		return Product{}, fmt.Errorf("update product %d: %w", p.ID, err)
	}
	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete product %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scan(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}
	p.CreatedAt = p.CreatedAt.UTC()
	p.UpdatedAt = p.UpdatedAt.UTC()
	return p, nil
}
