package services

import (
	"time"

	rtctokenbuilder "github.com/AgoraIO-Community/go-tokenbuilder/rtctokenbuilder"
)

// TokenService handles token generation logic
type TokenService struct {
	appID          string
	appCertificate string
}

// NewTokenService creates a new token service instance
func NewTokenService(appID, appCertificate string) *TokenService {
	return &TokenService{
		appID:          appID,
		appCertificate: appCertificate,
	}
}

// GenerateRTCToken generates an Agora RTC token
func (s *TokenService) GenerateRTCToken(channelName string, uid uint32, role string, expiryTime uint32) (string, int64, error) {
	if expiryTime == 0 {
		expiryTime = 480 // Default 8 minutes
	}

	// Convert role string to RTC role
	var rtcRole rtctokenbuilder.Role
	if role == "publisher" {
		rtcRole = rtctokenbuilder.RolePublisher
	} else {
		rtcRole = rtctokenbuilder.RoleSubscriber
	}

	// Calculate expiration timestamp
	expireTimestamp := uint32(time.Now().Unix()) + expiryTime
	expiresAt := time.Now().Add(time.Duration(expiryTime) * time.Second).Unix()

	// Build token with UID
	token, err := rtctokenbuilder.BuildTokenWithUid(
		s.appID,
		s.appCertificate,
		channelName,
		uid,
		rtcRole,
		expireTimestamp,
	)

	if err != nil {
		return "", 0, err
	}

	return token, expiresAt, nil
}
