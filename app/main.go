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
	fmt.Println(db)

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.Run()
}
