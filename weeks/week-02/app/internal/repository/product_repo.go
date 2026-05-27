package repository

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/domain"
)

type ProductRepository interface {
	GetProducts(ctx context.Context) ([]*domain.Product, error)
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	GetByName(ctx context.Context, name string) (*domain.Product, error)
	Create(ctx context.Context, product *domain.Product) error
	Update(ctx context.Context, id string, product *domain.Product) (*domain.Product, error)
	Delete(ctx context.Context, id string) error
}

type productRepository struct {
	mu       sync.RWMutex
	products map[string]*domain.Product
	nextID   int64
}

func NewProductRepository() ProductRepository {
	return &productRepository{
		products: make(map[string]*domain.Product),
		nextID:   0,
	}
}

func (r *productRepository) GetProducts(ctx context.Context) ([]*domain.Product, error) {
	products := make([]*domain.Product, 0, len(r.products))

	for _, product := range r.products {
		products = append(products, product)
	}

	return products, nil
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	products, ok := r.products[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}

	return products, nil
}

func (r *productRepository) GetByName(ctx context.Context, name string) (*domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.products {
		if p != nil && p.Name == name {
			return p, nil
		}
	}
	return nil, domain.ErrProductNotFound
}

func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
	id := strconv.FormatInt(atomic.AddInt64(&r.nextID, 1), 10)

	r.mu.Lock()
	r.products[id] = product
	r.mu.Unlock()

	return nil
}

func (r *productRepository) Update(ctx context.Context, id string, product *domain.Product) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[id] = product

	return product, nil
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.products, id)

	return nil
}
