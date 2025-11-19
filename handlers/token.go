package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rudra/omeagle-vitap-backend/models"
	"github.com/rudra/omeagle-vitap-backend/services"
)

type TokenHandler struct {
	tokenService *services.TokenService
}

// NewTokenHandler creates a new token handler
func NewTokenHandler(tokenService *services.TokenService) *TokenHandler {
	return &TokenHandler{
		tokenService: tokenService,
	}
}

// GenerateRTCToken generates an Agora RTC token
func (h *TokenHandler) GenerateRTCToken(c *gin.Context) {
	var req models.RTCTokenRequest

	// Bind and validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
		})
		return
	}

	// Default role to "publisher" if not specified
	if req.Role == "" {
		req.Role = "publisher"
	}

	// Default expiry to 480 seconds (8 minutes) if not specified
	if req.ExpiryTime == 0 {
		req.ExpiryTime = 480
	}

	// Generate token
	token, expiresAt, err := h.tokenService.GenerateRTCToken(
		req.ChannelName,
		req.UID,
		req.Role,
		req.ExpiryTime,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to generate RTC token",
			Message: err.Error(),
		})
		return
	}

	// Return response
	c.JSON(http.StatusOK, models.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
	})
}
