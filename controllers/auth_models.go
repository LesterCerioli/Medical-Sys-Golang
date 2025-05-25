package controllers

// TokenResponse represents the response structure for token generation.
type TokenResponse struct {
	Token     string `json:"token" example:"your_jwt_token"`
	ExpiresAt string `json:"expires_at" example:"2023-01-01T12:00:00Z"`
}

// ValidateTokenRequest represents the request structure for token validation.
type ValidateTokenRequest struct {
	Token string `json:"token" example:"jwt_token_to_validate" binding:"required"`
}

// ValidateTokenResponse represents the response structure for successful token validation.
type ValidateTokenResponse struct {
	Message string `json:"message" example:"Token is valid"`
}

// ErrorResponse represents a generic error response structure.
type ErrorResponse struct {
	Error   string `json:"error" example:"Error message"`
	Details string `json:"details,omitempty" example:"Detailed error information"`
}
