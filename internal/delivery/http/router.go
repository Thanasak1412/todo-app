package http

import (
	"github.com/gin-gonic/gin"

	"todo-app/internal/domain"
)

// NewRouter creates and configures the Gin router
func NewRouter(todoUseCase domain.TodoUseCase) *gin.Engine {
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Todo routes
	todoHandler := NewTodoHandler(todoUseCase)
	todoRoutes := router.Group("/todos")
	{
		todoRoutes.GET("", todoHandler.GetAll)
		todoRoutes.GET("/:id", todoHandler.GetByID)
		todoRoutes.POST("", todoHandler.Create)
		todoRoutes.PUT("/:id", todoHandler.Update)
		todoRoutes.DELETE("/:id", todoHandler.Delete)
	}

	return router
}
