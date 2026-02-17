package controller

import (
	"net/url"

	"github.com/metamedica/metamedica-auth-go/internal/config"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
)

// SmartController handles the logic for the SMART on FHIR configuration endpoint.
type SmartController struct {
	cfg *config.Config
	// In a real scenario, you might have a service to get the base URL.
	// For now, we'll hardcode it or derive it.
	baseURL string
}

// NewSmartController creates a new SmartController.
func NewSmartController(cfg *config.Config, baseURL string) *SmartController {
	return &SmartController{
		cfg:     cfg,
		baseURL: baseURL,
	}
}

// GetSmartConfiguration builds and returns the SMART configuration.
func (c *SmartController) GetSmartConfiguration() (*dto.SmartConfigurationDTO, error) {
	authURL, _ := url.JoinPath(c.baseURL, "/authorize")
	tokenURL, _ := url.JoinPath(c.baseURL, "/token")
	// introspection and revocation are not implemented yet.

	smartConfig := &dto.SmartConfigurationDTO{
		AuthorizationEndpoint: authURL,
		TokenEndpoint:         tokenURL,
		ScopesSupported: []string{
			"openid",
			"fhirUser",
			"launch",
			"launch/patient",
			"patient/*.read",
			"patient/*.write",
			"user/*.read",
			"user/*.write",
		},
		ResponseTypesSupported: []string{"code"},
		Capabilities: []string{
			"launch-standalone",
			"client-public",
			"client-confidential-symmetric",
			"context-standalone-patient",
		},
		CodeChallengeMethodsSupported: []string{"S256"},
	}

	return smartConfig, nil
}
