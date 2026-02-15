package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/services"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/utils"
)

type BookHandler struct {
	bookService *services.BookService
}

func NewBookHandler(bookService *services.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

// GetAllBooks handles GET /api/books
func (h *BookHandler) GetAllBooks(c *gin.Context) {
	books, err := h.bookService.GetAllBooks()
	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to retrieve books")
		return
	}

	utils.SuccessResponse(c, 200, books)
}

// GetBookByID handles GET /api/books/:id
func (h *BookHandler) GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, 400, "Invalid book ID")
		return
	}

	book, err := h.bookService.GetBookByID(id)
	if err != nil {
		utils.ErrorResponse(c, 404, err.Error())
		return
	}

	utils.SuccessResponse(c, 200, book)
}

// CreateBook handles POST /api/books
func (h *BookHandler) CreateBook(c *gin.Context) {
	var req models.BookRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request body: "+err.Error())
		return
	}

	username := c.GetString("username")

	book, err := h.bookService.CreateBook(&req, username)
	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to create book")
		return
	}

	utils.SuccessResponse(c, 201, book)
}

// UpdateBook handles PUT /api/books/:id
func (h *BookHandler) UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, 400, "Invalid book ID")
		return
	}

	var req models.BookRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request body: "+err.Error())
		return
	}

	username := c.GetString("username")

	book, err := h.bookService.UpdateBook(id, &req, username)
	if err != nil {
		utils.ErrorResponse(c, 404, err.Error())
		return
	}

	utils.SuccessResponse(c, 200, book)
}

// DeleteBook handles DELETE /api/books/:id
func (h *BookHandler) DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, 400, "Invalid book ID")
		return
	}

	if err := h.bookService.DeleteBook(id); err != nil {
		utils.ErrorResponse(c, 404, err.Error())
		return
	}

	utils.SuccessResponse(c, 200, gin.H{"message": "Book deleted successfully"})
}
