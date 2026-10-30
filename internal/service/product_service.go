package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/rosa/go-orderflow-api/internal/repository"
)

// ProductService manages the product catalog.
type ProductService struct {
	products repository.ProductRepository
}

// NewProductService creates a ProductService.
func NewProductService(p repository.ProductRepository) *ProductService {
	return &ProductService{products: p}
}

// ProductInput carries the editable product fields.
type ProductInput struct {
	Name        string
	Description *string
	Price       int64
	Stock       int32
}

func (in ProductInput) validate() error {
	switch {
	case strings.TrimSpace(in.Name) == "":
		return fmt.Errorf("%w: name is required", domain.ErrValidation)
	case in.Price < 0:
		return fmt.Errorf("%w: price must be >= 0", domain.ErrValidation)
	case in.Stock < 0:
		return fmt.Errorf("%w: stock must be >= 0", domain.ErrValidation)
	}
	return nil
}

func (in ProductInput) apply(p *domain.Product) {
	p.Name, p.Description, p.Price, p.Stock = strings.TrimSpace(in.Name), in.Description, in.Price, in.Stock
}

// Create adds a product.
func (s *ProductService) Create(ctx context.Context, in ProductInput) (*domain.Product, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	p := &domain.Product{}
	in.apply(p)
	if err := s.products.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Get returns one product.
func (s *ProductService) Get(ctx context.Context, id int64) (*domain.Product, error) {
	return s.products.GetByID(ctx, id)
}

// List returns a page of products and the total match count.
func (s *ProductService) List(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error) {
	switch f.Sort {
	case domain.SortNone, domain.SortPriceAsc, domain.SortPriceDesc:
	default:
		return nil, 0, fmt.Errorf("%w: sort must be price_asc or price_desc", domain.ErrValidation)
	}
	f.Query = strings.TrimSpace(f.Query)
	return s.products.List(ctx, f)
}

// Update replaces a product's editable fields.
func (s *ProductService) Update(ctx context.Context, id int64, in ProductInput) (*domain.Product, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	p := &domain.Product{ID: id}
	in.apply(p)
	if err := s.products.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Delete soft-deletes a product.
func (s *ProductService) Delete(ctx context.Context, id int64) error {
	return s.products.SoftDelete(ctx, id)
}
