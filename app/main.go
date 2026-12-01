package main

import (
	"net/http"
	"context"
	
	"fmt"
	"os"
	
	"github.com/gin-gonic/gin"
	
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx := context.Background()
	
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://development:development@localhost:5432/devopseshop"
		fmt.Println("DB_URL not set")
	}
	
	db, err := NewDB(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	
	hostname, err := os.Hostname()
	if err != nil {
		panic(err)
	}
	
	podIP := os.Getenv("POD_IP")
	if podIP == "" {
		podIP = "n/a"
		fmt.Println("POD_IP not set")
	}

	r := gin.Default()
	
	r.GET("/", func(c *gin.Context) {
		var res gin.H = make(gin.H)
		
		// {"products":[{"id":1, "amount": 20}]}
		
		products, err := db.GetProducts(c.Request.Context())
		if err != nil {
			// TODO maybe handle nicely? don't send go error to client
			res["error"] = err.Error()
			c.JSON(http.StatusBadRequest, res)
			return
		}
		
		res["products"] = products 
		
		res["pod_hostname"] = hostname
		res["pod_ip"] = podIP
	
		c.JSON(http.StatusOK, res)
	})
	
	r.POST("/buy", func(c *gin.Context) {
		var res gin.H = make(gin.H)
	
		var req struct {
			Products []Order
		}
		
		err := c.ShouldBindJSON(&req)
		if err != nil {
			res["error"] = "bad json"
			c.JSON(http.StatusBadRequest, res)
			return
		}
		
		err = db.BuyProducts(c.Request.Context(), req.Products)
		if err != nil {
			res["error"] = err.Error()
			c.JSON(http.StatusBadRequest, res)
			return
		}
	
		c.JSON(http.StatusOK, res)
	})
	
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	r.Run()
}
