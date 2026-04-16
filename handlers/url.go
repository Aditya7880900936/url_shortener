package handlers

import (
	"net/http"
	"time"
	"url-shortener/config"
	"url-shortener/utils"

	"github.com/gin-gonic/gin"
)

type Request struct {
	URL    string `json:"url"`
	Alias  string `json:"alias"`
	Expiry int    `json:"expiry"` // seconds
}

func ShortenURL(c *gin.Context) {
	var body Request

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid"})
		return
	}

	code := body.Alias
	if code == "" {
		code = utils.GenerateCode(6)
	}

	exp := time.Duration(body.Expiry) * time.Second
	if exp == 0 {
		exp = 24 * time.Hour
	}

	err := config.RDB.Set(config.Ctx, code, body.URL, exp).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_url": "http://localhost:8080/" + code,
	})
}

func RedirectURL(c *gin.Context) {
	code := c.Param("code")

	url, err := config.RDB.Get(config.Ctx, code).Result()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	c.Redirect(http.StatusFound, url)
}