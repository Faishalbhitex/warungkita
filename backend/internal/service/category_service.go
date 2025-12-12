package service

import (
	"errors"
	"warungkita/internal/models"
	"warungkita/internal/repository"

	"github.com/google/uuid"
)

//@service:category-interface-begin
type CategoryService interface {
	CreateCategory(category *models.Category) error
	GetCategory(id uuid.UUID) (*models.Category, error)
	GetCategoryBySlug(slug string) (*models.Category, error)
	UpdateCategory(category *models.Category) error
	DeleteCategory(id uuid.UUID) error
	ListCategories(includeInactive bool) ([]models.Category, error)
}
//@service:category-interface-end

//@service:category-implementation-begin
type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) CreateCategory(category *models.Category) error {
	if category.Name == "" {
		return errors.New("category name is required")
	}
	if category.Slug == "" {
		return errors.New("category slug is required")
	}
	
	return s.categoryRepo.Create(category)
}

func (s *categoryService) GetCategory(id uuid.UUID) (*models.Category, error) {
	return s.categoryRepo.FindByID(id)
}

func (s *categoryService) GetCategoryBySlug(slug string) (*models.Category, error) {
	return s.categoryRepo.FindBySlug(slug)
}

func (s *categoryService) UpdateCategory(category *models.Category) error {
	if category.Name == "" {
		return errors.New("category name is required")
	}
	if category.Slug == "" {
		return errors.New("category slug is required")
	}
	
	return s.categoryRepo.Update(category)
}

func (s *categoryService) DeleteCategory(id uuid.UUID) error {
	return s.categoryRepo.Delete(id)
}

func (s *categoryService) ListCategories(includeInactive bool) ([]models.Category, error) {
	return s.categoryRepo.List(includeInactive)
}
//@service:category-implementation-end
