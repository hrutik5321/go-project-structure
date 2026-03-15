package middleware

import (
	"net/http"

	"folderstructure-go/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Recovery(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered", zap.Any("panic", rec), zap.String("path", c.Request.URL.Path))
				utils.WriteError(c, http.StatusInternalServerError, "PANIC_RECOVERED", "internal server error")
				c.Abort()
			}
		}()

		c.Next()
	}
}
