package services

import (
	"database/sql"
	"errors"

	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/repositories"
)

type BookService struct {
	bookRepo *repositories.BookRepository
}

func NewBookService(bookRepo *repositories.BookRepository) *BookService {
	return &BookService{bookRepo: bookRepo}
}

// CalculateThickness calculates book thickness based on total pages
func CalculateThickness(totalPage int) string {
	if totalPage <= 100 {
		return "tipis"
	}
	return "tebal"
}

// GetAllBooks retrieves all books
func (s *BookService) GetAllBooks() ([]models.Book, error) {
	return s.bookRepo.GetAllBooks()
}

// GetBookByID retrieves a book by ID
func (s *BookService) GetBookByID(id int) (*models.Book, error) {
	book, err := s.bookRepo.GetBookByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("book not found")
		}
		return nil, err
	}
	return book, nil
}

// CreateBook creates a new book
func (s *BookService) CreateBook(req *models.BookRequest, username string) (*models.Book, error) {
	// Calculate thickness
	thickness := CalculateThickness(req.TotalPage)

	book := &models.Book{
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		ReleaseYear: req.ReleaseYear,
		Price:       req.Price,
		TotalPage:   req.TotalPage,
		Thickness:   thickness,
		CategoryID:  req.CategoryID,
		CreatedBy:   &username,
	}

	if err := s.bookRepo.CreateBook(book); err != nil {
		return nil, err
	}

	return book, nil
}

// UpdateBook updates an existing book
func (s *BookService) UpdateBook(id int, req *models.BookRequest, username string) (*models.Book, error) {
	// Check if book exists
	book, err := s.bookRepo.GetBookByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("book not found")
		}
		return nil, err
	}

	// Calculate thickness
	thickness := CalculateThickness(req.TotalPage)

	// Update fields
	book.Title = req.Title
	book.Description = req.Description
	book.ImageURL = req.ImageURL
	book.ReleaseYear = req.ReleaseYear
	book.Price = req.Price
	book.TotalPage = req.TotalPage
	book.Thickness = thickness
	book.CategoryID = req.CategoryID
	book.ModifiedBy = &username

	if err := s.bookRepo.UpdateBook(book); err != nil {
		return nil, err
	}

	return book, nil
}

// DeleteBook deletes a book by ID
func (s *BookService) DeleteBook(id int) error {
	err := s.bookRepo.DeleteBook(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("book not found")
		}
		return err
	}
	return nil
}
