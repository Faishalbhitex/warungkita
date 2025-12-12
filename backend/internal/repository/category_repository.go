package repository

import (
	"errors"
	"warungkita/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

//@repository:category-interface-begin
type CategoryRepository interface {
	Create(category *models.Category) error
	FindByID(id uuid.UUID) (*models.Category, error)
	FindBySlug(slug string) (*models.Category, error)
	Update(category *models.Category) error
	Delete(id uuid.UUID) error
	List(includeInactive bool) ([]models.Category, error)
}
//@repository:category-interface-end

//@repository:category-implementation-begin
type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(category *models.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepository) FindByID(id uuid.UUID) (*models.Category, error) {
	var category models.Category
	err := r.db.Where("id = ?", id).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) FindBySlug(slug string) (*models.Category, error) {
	var category models.Category
	err := r.db.Where("slug = ?", slug).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) Update(category *models.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Category{}, id).Error
}

func (r *categoryRepository) List(includeInactive bool) ([]models.Category, error) {
	var categories []models.Category
	query := r.db

	if !includeInactive {
		query = query.Where("is_active = ?", true)
	}

	err := query.Order("name ASC").Find(&categories).Error
	return categories, err
}
//@repository:category-implementation-end
