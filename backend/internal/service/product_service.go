package service

import (
	"errors"
	"warungkita/internal/models"
	"warungkita/internal/repository"

	"github.com/google/uuid"
)

//@service:product-interface-begin
type ProductService interface {
	CreateProduct(product *models.Product) error
	GetProduct(id uuid.UUID) (*models.Product, error)
	GetProductBySlug(slug string) (*models.Product, error)
	UpdateProduct(product *models.Product) error
	DeleteProduct(id uuid.UUID) error
	ListProducts(categoryID *uuid.UUID, limit, offset int) ([]models.Product, int64, error)
	SearchProducts(keyword string, limit, offset int) ([]models.Product, int64, error)
	GetFeaturedProducts(limit int) ([]models.Product, error)
}
//@service:product-interface-end

//@service:product-implementation-begin
type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) CreateProduct(product *models.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("product price must be greater than 0")
	}
	if product.Stock < 0 {
		return errors.New("product stock cannot be negative")
	}
	
	return s.productRepo.Create(product)
}

func (s *productService) GetProduct(id uuid.UUID) (*models.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) GetProductBySlug(slug string) (*models.Product, error) {
	return s.productRepo.FindBySlug(slug)
}

func (s *productService) UpdateProduct(product *models.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.Price <= 0 {
		return errors.New("product price must be greater than 0")
	}
	if product.Stock < 0 {
		return errors.New("product stock cannot be negative")
	}
	
	return s.productRepo.Update(product)
}

func (s *productService) DeleteProduct(id uuid.UUID) error {
	return s.productRepo.Delete(id)
}

func (s *productService) ListProducts(categoryID *uuid.UUID, limit, offset int) ([]models.Product, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	return s.productRepo.List(categoryID, limit, offset)
}

func (s *productService) SearchProducts(keyword string, limit, offset int) ([]models.Product, int64, error) {
	if keyword == "" {
		return nil, 0, errors.New("search keyword is required")
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	return s.productRepo.Search(keyword, limit, offset)
}

func (s *productService) GetFeaturedProducts(limit int) ([]models.Product, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	
	return s.productRepo.GetFeatured(limit)
}
//@service:product-implementation-end
