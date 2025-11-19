package models

// RTCTokenRequest represents the request body for RTC token generation
type RTCTokenRequest struct {
	ChannelName string `json:"channelName" binding:"required"`
	UID         uint32 `json:"uid" binding:"required"`
	Role        string `json:"role"`       // Optional, defaults to "publisher"
	ExpiryTime  uint32 `json:"expiryTime"` // Optional, defaults to 480 seconds (8 minutes)
}

// TokenResponse represents the response for token generation
type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expiresAt"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
