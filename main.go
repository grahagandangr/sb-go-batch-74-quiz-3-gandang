package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/config"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/handlers"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/middleware"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/repositories"
	"github.com/grahagandangr/sb-go-batch-74-quiz-3/services"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to database
	if err := config.ConnectDatabase(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer config.CloseDatabase()

	// Initialize repositories
	userRepo := repositories.NewUserRepository(config.DB)
	categoryRepo := repositories.NewCategoryRepository(config.DB)
	bookRepo := repositories.NewBookRepository(config.DB)

	// Initialize services
	authService := services.NewAuthService(userRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	bookService := services.NewBookService(bookRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	bookHandler := handlers.NewBookHandler(bookService)

	// Setup Gin router
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Authentication routes (public)
		users := api.Group("/users")
		{
			users.POST("/login", authHandler.Login)
			users.POST("/register", authHandler.Register) // Optional: for testing
		}

		// Category routes (protected)
		categories := api.Group("/categories")
		categories.Use(middleware.AuthMiddleware())
		{
			categories.GET("", categoryHandler.GetAllCategories)
			categories.POST("", categoryHandler.CreateCategory)
			categories.GET("/:id", categoryHandler.GetCategoryByID)
			categories.PUT("/:id", categoryHandler.UpdateCategory)
			categories.DELETE("/:id", categoryHandler.DeleteCategory)
			categories.GET("/:id/books", categoryHandler.GetBooksByCategoryID)
		}

		// Book routes (protected)
		books := api.Group("/books")
		books.Use(middleware.AuthMiddleware())
		{
			books.GET("", bookHandler.GetAllBooks)
			books.POST("", bookHandler.CreateBook)
			books.GET("/:id", bookHandler.GetBookByID)
			books.PUT("/:id", bookHandler.UpdateBook)
			books.DELETE("/:id", bookHandler.DeleteBook)
		}
	}

	// Setup graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		log.Println("Shutting down server...")
		config.CloseDatabase()
		os.Exit(0)
	}()

	// Start server
	port := ":" + config.AppConfig.Port
	log.Printf("Server starting on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}