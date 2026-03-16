package main

import (
	"github.com/gin-gonic/gin"
)


func main() {
	ConnectDB()
	r := gin.Default()

	//routers 
	r.GET("/books", GetBooks)
	r.POST("/books",CreateBook)

	r.Run(":6060")
}