package repositories

import (
	"database/sql"

	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
)

type CategoryRepository struct {
	DB *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

// GetAllCategories retrieves all categories
func (r *CategoryRepository) GetAllCategories() ([]models.Category, error) {
	query := `
		SELECT id, name, created_at, created_by, modified_at, modified_by
		FROM categories
		ORDER BY id
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.CreatedAt,
			&category.CreatedBy,
			&category.ModifiedAt,
			&category.ModifiedBy,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

// GetCategoryByID retrieves a category by ID
func (r *CategoryRepository) GetCategoryByID(id int) (*models.Category, error) {
	category := &models.Category{}
	query := `
		SELECT id, name, created_at, created_by, modified_at, modified_by
		FROM categories
		WHERE id = $1
	`
	err := r.DB.QueryRow(query, id).Scan(
		&category.ID,
		&category.Name,
		&category.CreatedAt,
		&category.CreatedBy,
		&category.ModifiedAt,
		&category.ModifiedBy,
	)
	if err != nil {
		return nil, err
	}
	return category, nil
}

// CreateCategory creates a new category
func (r *CategoryRepository) CreateCategory(category *models.Category) error {
	query := `
		INSERT INTO categories (name, created_by)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	return r.DB.QueryRow(query, category.Name, category.CreatedBy).
		Scan(&category.ID, &category.CreatedAt)
}

// UpdateCategory updates an existing category
func (r *CategoryRepository) UpdateCategory(category *models.Category) error {
	query := `
		UPDATE categories
		SET name = $1, modified_at = NOW(), modified_by = $2
		WHERE id = $3
		RETURNING modified_at
	`
	return r.DB.QueryRow(query, category.Name, category.ModifiedBy, category.ID).
		Scan(&category.ModifiedAt)
}

// DeleteCategory deletes a category by ID
func (r *CategoryRepository) DeleteCategory(id int) error {
	query := `DELETE FROM categories WHERE id = $1`
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetBooksByCategoryID retrieves all books for a specific category
func (r *CategoryRepository) GetBooksByCategoryID(categoryID int) ([]models.Book, error) {
	query := `
		SELECT id, title, description, image_url, release_year, price, total_page, thickness, category_id,
		       created_at, created_by, modified_at, modified_by
		FROM books
		WHERE category_id = $1
		ORDER BY id
	`
	rows, err := r.DB.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Description,
			&book.ImageURL,
			&book.ReleaseYear,
			&book.Price,
			&book.TotalPage,
			&book.Thickness,
			&book.CategoryID,
			&book.CreatedAt,
			&book.CreatedBy,
			&book.ModifiedAt,
			&book.ModifiedBy,
		)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}
