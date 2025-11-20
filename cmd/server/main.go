package main

import (
	"log"

	"antigravity/internal/api"
	"antigravity/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/health", api.HealthCheck)
	r.GET("/hello", api.GetHello)

	// Protected routes
	authorized := r.Group("/")
	authorized.Use(middleware.AuthMiddleware())
	{
		authorized.GET("/books", api.GetBooks)
		authorized.POST("/books", api.CreateBook)
		authorized.GET("/books/:id", api.GetBook)
		authorized.PUT("/books/:id", api.UpdateBook)
		authorized.DELETE("/books/:id", api.DeleteBook)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
