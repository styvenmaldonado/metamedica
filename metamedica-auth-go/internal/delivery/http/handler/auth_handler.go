package handler

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
)

// AuthHandler manages the routing for OAuth 2.0 Authorization endpoint.
type AuthHandler struct {
	controller *controller.AuthController
	templates  map[string]*template.Template
}

// NewAuthHandler creates a new AuthHandler and pre-parses the templates.
func NewAuthHandler(c *controller.AuthController) *AuthHandler {
	// Pre-parse templates
	templates := make(map[string]*template.Template)
	templates["login"] = template.Must(template.ParseFiles("web/templates/login.html"))
	templates["mfa_challenge"] = template.Must(template.ParseFiles("web/templates/mfa_challenge.html"))
	templates["mfa_setup"] = template.Must(template.ParseFiles("web/templates/mfa_setup.html"))

	return &AuthHandler{
		controller: c,
		templates:  templates,
	}
}

// RegisterRoutes adds the authorization endpoint to the router.
func (h *AuthHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/authorize", h.authorizeHandler).Methods(http.MethodGet)
}

// authorizeHandler validates the authorization request and shows the login form.
func (h *AuthHandler) authorizeHandler(w http.ResponseWriter, r *http.Request) {
	authReq, appErr := h.controller.ValidateAuthorizeRequest(r)
	if appErr != nil {
		// In a real app, you might want a prettier error page
		apperror.RespondWithError(w, appErr)
		return
	}

	h.ShowLoginPage(w, authReq, nil)
}

// ShowLoginPage renders the login page with the necessary OAuth2 parameters.
// It can also display an error message.
func (h *AuthHandler) ShowLoginPage(w http.ResponseWriter, data *dto.AuthorizationRequest, loginErr error) {
	// Define a struct specifically for the template to hold the parsed scopes
	tmplData := struct {
		*dto.AuthorizationRequest
		ParsedScopes []string
		Error        string
	}{
		AuthorizationRequest: data,
		ParsedScopes:         strings.Split(data.Scope, " "),
	}

	if loginErr != nil {
		tmplData.Error = loginErr.Error()
	}

	tmpl := h.templates["login"]
	if err := tmpl.Execute(w, tmplData); err != nil {
		log.Printf("Error executing template: %v", err)
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Internal Server Error"), apperror.ErrCodeInternal))
	}
}

// ShowMFAChallengePage renders the MFA challenge page.
func (h *AuthHandler) ShowMFAChallengePage(w http.ResponseWriter, data *dto.AuthorizationRequest, pageErr error) {
	tmplData := struct {
		AuthorizationRequest *dto.AuthorizationRequest
		Error                string
	}{
		AuthorizationRequest: data,
	}

	if pageErr != nil {
		tmplData.Error = pageErr.Error()
	}

	tmpl := h.templates["mfa_challenge"]
	if err := tmpl.Execute(w, tmplData); err != nil {
		log.Printf("Error executing template: %v", err)
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Internal Server Error"), apperror.ErrCodeInternal))
	}
}

// ShowMFASetupPage renders the MFA setup page with QR code.
func (h *AuthHandler) ShowMFASetupPage(w http.ResponseWriter, authReq *dto.AuthorizationRequest, mfaData *dto.InitiateMFAEnrollmentResponse, pageErr error) {
	tmplData := struct {
		AuthorizationRequest *dto.AuthorizationRequest
		MFAData              *dto.InitiateMFAEnrollmentResponse
		QRCodeSafeURL        template.URL
		Error                string
	}{
		AuthorizationRequest: authReq,
		MFAData:              mfaData,
		QRCodeSafeURL:        template.URL(mfaData.QRCodeImageURL),
	}

	if pageErr != nil {
		tmplData.Error = pageErr.Error()
	}

	tmpl := h.templates["mfa_setup"]
	if err := tmpl.Execute(w, tmplData); err != nil {
		log.Printf("Error executing template: %v", err)
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Internal Server Error"), apperror.ErrCodeInternal))
	}
}
