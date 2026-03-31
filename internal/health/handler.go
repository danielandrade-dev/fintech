package health

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Handle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}