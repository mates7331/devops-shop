package main

import (
	"net/http"
	"context"
	
	"github.com/gin-gonic/gin"
	
	"fmt"
)

func main() {
	ctx := context.Background()
	db := NewDB(ctx)
	
	products, err := db.GetProducts()
	if err != nil {
		panic(err)
	}
	
	fmt.Println(products)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.Run()
}
