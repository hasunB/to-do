package main

import (
	"log"
	"net/http"
	todoHandlers "todo-api/internals/interface/http/handlers/todo"
	userHandlers "todo-api/internals/interface/http/handlers/users"
	"todo-api/internals/infrastructure/config"
	"todo-api/internals/infrastructure/database"
	middleware "todo-api/internals/interface/http/middleware/user"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load configuration", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database", err)
	}

	defer pool.Close()

	// Create a Gin router with default middleware (logger and recovery)
	router := gin.Default()
	router.SetTrustedProxies(nil)

	// Define a simple GET endpoint
	router.GET("/", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message":  "pong is pong",
			"status":   "success",
			"database": "connected",
		})
	})

	router.POST("/auth/register", userHandlers.CreateUserHandler(pool))
	router.POST("/auth/login", userHandlers.LoginHandler(pool, cfg))

	protected := router.Group("/todos")
	protected.Use(middleware.AuthMiddleware(cfg))

	{
		protected.POST("", todoHandlers.CreateTodoHandler(pool))
		protected.GET("", todoHandlers.GetAllTodoHandler(pool))
		protected.GET("/:id", todoHandlers.GetTodoByIDHandler(pool))
		protected.PUT("/:id", todoHandlers.UpdateTodoHandler(pool))
		protected.DELETE("/:id", todoHandlers.DeleteTodoHandler(pool))
	}

	// Middleware Test Route
	router.GET("/test/protected", middleware.AuthMiddleware(cfg), userHandlers.TestProtectedHandler())

	router.Run(":" + cfg.Port)

}
