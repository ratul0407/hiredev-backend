package server

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ratul0407/hiredev-backend/internal/config"
)

func NewRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Server is running",
		})
	})
	return router
}

func Start(cfg *config.Config) {
	if err := NewRouter().Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
