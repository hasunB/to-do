package main

import (
	"log"
	"net/http"
	todoHandlers "todo-api/internals/domain/todo/handlers"
	userHandlers "todo-api/internals/domain/user/handlers"
	"todo-api/internals/infrastructure/config"
	"todo-api/internals/infrastructure/database"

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
      "message": "pong is pong",
      "status": "success",
      "database": "connected",
    })
  })

  router.POST("/todos", todoHandlers.CreateTodoHandler(pool))
  router.GET("/todos", todoHandlers.GetAllTodoHandler(pool))
  router.GET("/todos/:id", todoHandlers.GetTodoByIDHandler(pool))
  router.PUT("/todos/:id", todoHandlers.UpdateTodoHandler(pool))
  router.DELETE("/todos/:id", todoHandlers.DeleteTodoHandler(pool))

  router.POST("/auth/register", userHandlers.CreateUserHandler(pool))
  router.POST("/auth/login", userHandlers.LoginHandler(pool, cfg))
  
  

  router.Run(":" + cfg.Port)
  
}