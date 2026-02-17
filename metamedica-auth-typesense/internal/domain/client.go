package domain

type Client struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	ClientID            string   `json:"client_id"`
	TenantID            string   `json:"tenant_id"`
	Type                string   `json:"type"`
	AllowedCallbackURLs []string `json:"allowed_callback_urls"`
	AllowedOrigins      []string `json:"allowed_origins"`
	IsActive            bool     `json:"is_active"` // Mapped from IsEnabled in typesense previously? Auth-go uses IsActive. I will use IsActive to match.
	Trusted             bool     `json:"trusted"`
}

type ClientEventDetail struct {
	Client Client `json:"client"`
}

type ClientDeletedEventDetail struct {
	ClientID string `json:"client_id"`
	TenantID string `json:"tenant_id"`
}
