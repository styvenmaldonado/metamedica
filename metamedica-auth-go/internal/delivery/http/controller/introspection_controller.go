package controller

import (
	"net/http"
	"strings"

	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
	"github.com/metamedica/metamedica-auth-go/internal/usecase"
)

type IntrospectionController struct {
	tokenService usecase.TokenService
}

func NewIntrospectionController(tokenService usecase.TokenService) *IntrospectionController {
	return &IntrospectionController{tokenService: tokenService}
}

func (c *IntrospectionController) Introspect(r *http.Request) (*dto.IntrospectionResponse, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	tokenString := r.Form.Get("token")

	if tokenString == "" {
		return &dto.IntrospectionResponse{Active: false}, nil
	}

	token, err := c.tokenService.IntrospectToken(r.Context(), tokenString)
	if err != nil {
		// Any error from validation (not found, expired, etc.) means the token is inactive.
		return &dto.IntrospectionResponse{Active: false}, nil
	}

	// If we are here, the token is active.
	return &dto.IntrospectionResponse{
		Active:    true,
		Scope:     strings.Join(token.Scopes, " "),
		ClientID:  token.ClientID,
		Username:  token.UserID,
		ExpiresAt: token.ExpiresAt.Unix(),
	}, nil
}
