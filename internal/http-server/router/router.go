package router

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	mwLogger "github.com/internships-backend/test-backend-deadsnxcks/internal/http-server/middleware/logger"
)

func New(
	log *slog.Logger, 
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	
	r := gin.New()

	r.Use(gin.Recovery())

	r.Use(mwLogger.New(log))

	api := r.Group("/")
	{
		api.GET("/_info", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
			})
		})
	}

	return r
}