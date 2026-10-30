package service

import (
	"context"
	"testing"

	"github.com/rosa/go-orderflow-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeProducts struct {
	items  map[int64]*domain.Product
	nextID int64
	last   domain.ProductFilter
}

func newFakeProducts() *fakeProducts { return &fakeProducts{items: map[int64]*domain.Product{}} }

func (f *fakeProducts) Create(_ context.Context, p *domain.Product) error {
	f.nextID++
	p.ID = f.nextID
	cp := *p
	f.items[p.ID] = &cp
	return nil
}

func (f *fakeProducts) GetByID(_ context.Context, id int64) (*domain.Product, error) {
	if p, ok := f.items[id]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}

func (f *fakeProducts) List(_ context.Context, fl domain.ProductFilter) ([]domain.Product, int64, error) {
	f.last = fl
	return nil, 0, nil
}

func (f *fakeProducts) Update(_ context.Context, p *domain.Product) error {
	if _, ok := f.items[p.ID]; !ok {
		return domain.ErrNotFound
	}
	cp := *p
	f.items[p.ID] = &cp
	return nil
}

func (f *fakeProducts) SoftDelete(_ context.Context, id int64) error {
	if _, ok := f.items[id]; !ok {
		return domain.ErrNotFound
	}
	delete(f.items, id)
	return nil
}

func TestProductCreateValidation(t *testing.T) {
	s, ctx := NewProductService(newFakeProducts()), context.Background()

	_, err := s.Create(ctx, ProductInput{Name: "  ", Price: 1, Stock: 1})
	assert.ErrorIs(t, err, domain.ErrValidation)
	_, err = s.Create(ctx, ProductInput{Name: "x", Price: -1, Stock: 1})
	assert.ErrorIs(t, err, domain.ErrValidation)
	_, err = s.Create(ctx, ProductInput{Name: "x", Price: 1, Stock: -1})
	assert.ErrorIs(t, err, domain.ErrValidation)

	p, err := s.Create(ctx, ProductInput{Name: " Mug ", Price: 1500, Stock: 3})
	require.NoError(t, err)
	assert.Equal(t, "Mug", p.Name)
}

func TestProductListSortValidation(t *testing.T) {
	f := newFakeProducts()
	s, ctx := NewProductService(f), context.Background()

	_, _, err := s.List(ctx, domain.ProductFilter{Sort: "name_asc"})
	assert.ErrorIs(t, err, domain.ErrValidation)

	_, _, err = s.List(ctx, domain.ProductFilter{Sort: domain.SortPriceDesc, Query: "  mug "})
	require.NoError(t, err)
	assert.Equal(t, "mug", f.last.Query)
}

func TestProductUpdateDeleteNotFound(t *testing.T) {
	s, ctx := NewProductService(newFakeProducts()), context.Background()
	_, err := s.Update(ctx, 99, ProductInput{Name: "x", Price: 1, Stock: 1})
	assert.ErrorIs(t, err, domain.ErrNotFound)
	assert.ErrorIs(t, s.Delete(ctx, 99), domain.ErrNotFound)
}
