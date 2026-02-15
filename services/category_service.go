package services

import (
	"database/sql"
	"errors"

	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/repositories"
)

type CategoryService struct {
	categoryRepo *repositories.CategoryRepository
}

func NewCategoryService(categoryRepo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

// GetAllCategories retrieves all categories
func (s *CategoryService) GetAllCategories() ([]models.Category, error) {
	return s.categoryRepo.GetAllCategories()
}

// GetCategoryByID retrieves a category by ID
func (s *CategoryService) GetCategoryByID(id int) (*models.Category, error) {
	category, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("category not found")
		}
		return nil, err
	}
	return category, nil
}

// CreateCategory creates a new category
func (s *CategoryService) CreateCategory(req *models.CategoryRequest, username string) (*models.Category, error) {
	category := &models.Category{
		Name:      req.Name,
		CreatedBy: &username,
	}

	if err := s.categoryRepo.CreateCategory(category); err != nil {
		return nil, err
	}

	return category, nil
}

// UpdateCategory updates an existing category
func (s *CategoryService) UpdateCategory(id int, req *models.CategoryRequest, username string) (*models.Category, error) {
	// Check if category exists
	category, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	// Update fields
	category.Name = req.Name
	category.ModifiedBy = &username

	if err := s.categoryRepo.UpdateCategory(category); err != nil {
		return nil, err
	}

	return category, nil
}

// DeleteCategory deletes a category by ID
func (s *CategoryService) DeleteCategory(id int) error {
	err := s.categoryRepo.DeleteCategory(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("category not found")
		}
		return err
	}
	return nil
}

// GetBooksByCategoryID retrieves all books for a specific category
func (s *CategoryService) GetBooksByCategoryID(categoryID int) ([]models.Book, error) {
	// Check if category exists
	_, err := s.categoryRepo.GetCategoryByID(categoryID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	return s.categoryRepo.GetBooksByCategoryID(categoryID)
}
