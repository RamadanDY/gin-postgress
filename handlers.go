package main

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}
func GetBooks(c *gin.Context) {

	rows, err := DB.Query(context.Background(),
		"SELECT id,title,author,quantity FROM books")

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	var books []Book

	for rows.Next() {
		var b Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Quantity)
		books = append(books, b)
	}

	c.JSON(http.StatusOK, books)
}


func CreateBook(c *gin.Context) {

	var b Book

	if err := c.BindJSON(&b); err != nil {
		return
	}

	_, err := DB.Exec(
		context.Background(),
		"INSERT INTO books (title,author,quantity) VALUES ($1,$2,$3)",
		b.Title,
		b.Author,
		b.Quantity,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "book created",
	})
}



