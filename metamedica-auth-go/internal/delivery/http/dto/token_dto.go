package dto

// TokenRequest represents the request body for the /token endpoint.
// It supports multiple grant types.
type TokenRequest struct {
	GrantType    string `json:"grant_type" binding:"required"`
	Code         string `json:"code"`
	RefreshToken string `json:"refresh_token"`
	RedirectURI  string `json:"redirect_uri" binding:"required"`
	ClientID     string `json:"client_id" binding:"required"`
	ClientSecret string `json:"client_secret"`
	CodeVerifier string `json:"code_verifier" binding:"omitempty,min=43,max=128"`
}

// TokenResponse represents the successful response from the /token endpoint.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// RevokeRequest represents the request body for the /revoke endpoint.
type RevokeRequest struct {
	Token        string `form:"token" binding:"required"`
	ClientID     string `form:"client_id"`
	ClientSecret string `form:"client_secret"`
}
