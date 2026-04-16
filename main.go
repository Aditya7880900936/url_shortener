package main

import (
	"url-shortener/config"
	"url-shortener/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	config.InitRedis()

	r := gin.Default()

	r.SetTrustedProxies([]string{"127.0.0.1"})
	routes.SetupRoutes(r)

	r.Run(":8080")
}
