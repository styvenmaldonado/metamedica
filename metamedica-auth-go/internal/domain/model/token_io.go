package model

// ClientAuthentication represents the authenticated client credentials.
type ClientAuthentication struct {
	ClientID string
	Secret   string // Can be a client_secret or a JWT assertion
}

// TokenResponse is the successful response from the token endpoint, as per RFC 6749.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	Patient      string `json:"patient,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}
