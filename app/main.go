package main

import (
	"net/http"
	"context"
	
	"fmt"
	"os"
	
	"github.com/gin-gonic/gin"
	
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func MustGetenv(key string) string {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		panic(fmt.Sprintf("environment variable %s is not set", key))
	}
	return val
}


func main() {
	ctx := context.Background()
	db, err := NewDB(ctx, "") // reads from env vars
	if err != nil {
		panic(err)
	}
	
	err = RunMigrations(db.pool)
	if err != nil {
		panic(err)
	}
	
	err = RunSeed(ctx, db.pool)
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
			// TODO log error to db
			// res["error"] = err.Error()
			res["error"] = "unexpected error has occurred"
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
			// TODO log error to db
			// res["error"] = err.Error()
			res["error"] = "unexpected error has occurred"
			c.JSON(http.StatusBadRequest, res)
			return
		}
	
		c.JSON(http.StatusOK, res)
	})
	
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	
	
	// Liveness: is the process alive?
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})

	// Readiness: can we serve traffic?
	r.GET("/readyz", func(c *gin.Context) {
		err := db.pool.Ping(ctx)
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not ready",
				"reason": "database unreachable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	r.Run()
}
