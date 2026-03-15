package utils

import "github.com/gin-gonic/gin"

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": APIError{Code: code, Message: message}})
}

func WriteSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}
