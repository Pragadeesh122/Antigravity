package api

import (
	"net/http"

	"antigravity/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var books = []models.Book{
	{ID: "1", Title: "The Go Programming Language", Author: "Alan A. A. Donovan"},
	{ID: "2", Title: "Clean Code", Author: "Robert C. Martin"},
}

func GetBooks(c *gin.Context) {
	c.JSON(http.StatusOK, books)
}

func CreateBook(c *gin.Context) {
	var newBook models.Book
	// BindJSON reads the request body and maps the JSON to the struct
	if err := c.BindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newBook.ID = uuid.New().String()
	books = append(books, newBook)
	c.JSON(http.StatusCreated, newBook)
}

func GetBook(c *gin.Context) {
	id := c.Param("id")
	for _, a := range books {
		if a.ID == id {
			c.JSON(http.StatusOK, a)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "book not found"})
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")
	var updatedBook models.Book
	// BindJSON reads the request body and maps the JSON to the struct
	if err := c.BindJSON(&updatedBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, a := range books {
		if a.ID == id {
			updatedBook.ID = id // Ensure ID remains the same
			books[i] = updatedBook
			c.JSON(http.StatusOK, updatedBook)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "book not found"})
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")
	for i, a := range books {
		if a.ID == id {
			books = append(books[:i], books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "book deleted"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "book not found"})
}
