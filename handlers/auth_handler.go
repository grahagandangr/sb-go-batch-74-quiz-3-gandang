package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/models"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/services"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/utils"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request body")
		return
	}

	response, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		utils.ErrorResponse(c, 401, err.Error())
		return
	}

	utils.SuccessResponse(c, 200, response)
}

// Register handles user registration (optional, for testing)
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request body")
		return
	}

	user, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		utils.ErrorResponse(c, 400, err.Error())
		return
	}

	utils.SuccessResponse(c, 201, user)
}
