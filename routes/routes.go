package routes

import (
	"url-shortener/handlers"
	"url-shortener/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(middleware.RateLimiter())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.POST("/shorten", handlers.ShortenURL)
	r.GET("/:code", handlers.RedirectURL)
}