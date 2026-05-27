package service

import (
	"context"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/domain"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-02/app/internal/repository"
)

type ProductService interface {
	GetProducts(ctx context.Context) ([]*domain.Product, error)
	AddProduct(ctx context.Context, product *domain.Product) (*domain.Product, error)
	GetProductByID(ctx context.Context, id string) (*domain.Product, error)
	UpdateProductByID(ctx context.Context, id string, product *domain.Product) (*domain.Product, error)
	DeleteProductByID(ctx context.Context, id string) error
}
type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

func (s *productService) GetProducts(ctx context.Context) ([]*domain.Product, error) {
	products, err := s.productRepo.GetProducts(ctx)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (s *productService) AddProduct(ctx context.Context, product *domain.Product) (*domain.Product, error) {
	_, err := s.productRepo.GetByName(ctx, product.Name)
	if err == nil {
		return nil, domain.ErrProductExists
	}

	err = s.productRepo.Create(ctx, product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) GetProductByID(ctx context.Context, id string) (*domain.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) UpdateProductByID(ctx context.Context, id string, product *domain.Product) (*domain.Product, error) {
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	product, err = s.productRepo.Update(ctx, id, product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) DeleteProductByID(ctx context.Context, id string) error {
	_, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = s.productRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
