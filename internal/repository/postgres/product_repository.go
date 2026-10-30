package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository/sqlc"
)

// ProductRepository is the Postgres-backed product store.
type ProductRepository struct {
	q *sqlc.Queries
}

// NewProductRepository creates a ProductRepository.
func NewProductRepository(db sqlc.DBTX) *ProductRepository {
	return &ProductRepository{q: sqlc.New(db)}
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	row, err := r.q.CreateProduct(ctx, sqlc.CreateProductParams{
		Name: p.Name, Description: toText(p.Description), Price: p.Price, Stock: p.Stock,
	})
	if err != nil {
		return err
	}
	*p = *toProduct(row)
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	row, err := r.q.GetProductByID(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	return toProduct(row), nil
}

func (r *ProductRepository) List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error) {
	total, err := r.q.CountProducts(ctx, f.Query)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListProducts(ctx, sqlc.ListProductsParams{
		Q: f.Query, Sort: f.Sort, PageLimit: int32(f.Limit), PageOffset: int32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Product, 0, len(rows))
	for _, row := range rows {
		out = append(out, *toProduct(row))
	}
	return out, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	row, err := r.q.UpdateProduct(ctx, sqlc.UpdateProductParams{
		ID: p.ID, Name: p.Name, Description: toText(p.Description), Price: p.Price, Stock: p.Stock,
	})
	if err != nil {
		return mapErr(err)
	}
	*p = *toProduct(row)
	return nil
}

func (r *ProductRepository) SoftDelete(ctx context.Context, id int64) error {
	n, err := r.q.SoftDeleteProduct(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func toProduct(r sqlc.Product) *domain.Product {
	p := &domain.Product{
		ID: r.ID, Name: r.Name, Price: r.Price, Stock: r.Stock,
		CreatedAt: r.CreatedAt.Time, UpdatedAt: r.UpdatedAt.Time,
	}
	if r.Description.Valid {
		d := r.Description.String
		p.Description = &d
	}
	return p
}

func toText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
