package repositories

import (
	"database/sql"

	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
)

type BookRepository struct {
	DB *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{DB: db}
}

// GetAllBooks retrieves all books
func (r *BookRepository) GetAllBooks() ([]models.Book, error) {
	query := `
		SELECT id, title, description, image_url, release_year, price, total_page, thickness, category_id,
		       created_at, created_by, modified_at, modified_by
		FROM books
		ORDER BY id
	`
	rows, err := r.DB.Query(query)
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

// GetBookByID retrieves a book by ID
func (r *BookRepository) GetBookByID(id int) (*models.Book, error) {
	book := &models.Book{}
	query := `
		SELECT id, title, description, image_url, release_year, price, total_page, thickness, category_id,
		       created_at, created_by, modified_at, modified_by
		FROM books
		WHERE id = $1
	`
	err := r.DB.QueryRow(query, id).Scan(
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
	return book, nil
}

// CreateBook creates a new book
func (r *BookRepository) CreateBook(book *models.Book) error {
	query := `
		INSERT INTO books (title, description, image_url, release_year, price, total_page, thickness, category_id, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at
	`
	return r.DB.QueryRow(
		query,
		book.Title,
		book.Description,
		book.ImageURL,
		book.ReleaseYear,
		book.Price,
		book.TotalPage,
		book.Thickness,
		book.CategoryID,
		book.CreatedBy,
	).Scan(&book.ID, &book.CreatedAt)
}

// UpdateBook updates an existing book
func (r *BookRepository) UpdateBook(book *models.Book) error {
	query := `
		UPDATE books
		SET title = $1, description = $2, image_url = $3, release_year = $4, price = $5,
		    total_page = $6, thickness = $7, category_id = $8, modified_at = NOW(), modified_by = $9
		WHERE id = $10
		RETURNING modified_at
	`
	return r.DB.QueryRow(
		query,
		book.Title,
		book.Description,
		book.ImageURL,
		book.ReleaseYear,
		book.Price,
		book.TotalPage,
		book.Thickness,
		book.CategoryID,
		book.ModifiedBy,
		book.ID,
	).Scan(&book.ModifiedAt)
}

// DeleteBook deletes a book by ID
func (r *BookRepository) DeleteBook(id int) error {
	query := `DELETE FROM books WHERE id = $1`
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
