package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func writeError(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

func writeMessage(c *gin.Context, code int, key string, value any) {
	c.JSON(code, gin.H{key: value})
}

func writeInternalError(c *gin.Context) {
	writeError(c, http.StatusInternalServerError, "something went wrong")
}
