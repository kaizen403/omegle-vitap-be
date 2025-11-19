package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rudra/omeagle-vitap-backend/models"
)

// ErrorHandler is a middleware that handles errors from handlers
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// Return JSON error response
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "Internal Server Error",
				Message: err.Error(),
			})
		}
	}
}
