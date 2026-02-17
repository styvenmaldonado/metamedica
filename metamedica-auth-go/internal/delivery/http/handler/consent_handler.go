package handler

import (
	"errors"
	"html/template"
	"net/http"
	"net/url"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
)

type ConsentHandler struct {
	controller *controller.ConsentController
	templates  map[string]*template.Template
}

func NewConsentHandler(c *controller.ConsentController) *ConsentHandler {
	templates := make(map[string]*template.Template)
	templates["consent"] = template.Must(template.ParseFiles("web/templates/consent.html"))
	return &ConsentHandler{
		controller: c,
		templates:  templates,
	}
}

func (h *ConsentHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/consent", h.showConsentPage).Methods(http.MethodGet)
	router.HandleFunc("/consent", h.handleConsent).Methods(http.MethodPost)
}

func (h *ConsentHandler) showConsentPage(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	clientID := query.Get("client_id")
	scope := query.Get("scope")

	client, scopes, err := h.controller.GetClientAndScopes(r.Context(), clientID, scope)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid client or scope"), apperror.ErrCodeValidation))
		return
	}

	data := struct {
		Client        interface{}
		Scopes        []string
		OriginalQuery url.Values
	}{
		Client:        client,
		Scopes:        scopes,
		OriginalQuery: query,
	}

	h.templates["consent"].Execute(w, data)
}

func (h *ConsentHandler) handleConsent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to parse form"), apperror.ErrCodeValidation))
		return
	}

	decision := r.PostForm.Get("decision")
	redirectURI := r.PostForm.Get("redirect_uri")

	if decision == "approve" {
		authReq := &dto.AuthorizationRequest{
			ClientID:            r.PostForm.Get("client_id"),
			RedirectURI:         r.PostForm.Get("redirect_uri"),
			ResponseType:        r.PostForm.Get("response_type"),
			Scope:               r.PostForm.Get("scope"),
			State:               r.PostForm.Get("state"),
			CodeChallenge:       r.PostForm.Get("code_challenge"),
			CodeChallengeMethod: r.PostForm.Get("code_challenge_method"),
			Launch:              r.PostForm.Get("launch"),
		}

		authCode, err := h.controller.GrantConsentAndCreateCode(r, authReq)
		if err != nil {
			apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to process consent"), apperror.ErrCodeInternal))
			return
		}

		// Redirect to the client's callback URL with the authorization code.
		redirectURL, _ := url.Parse(authCode.RedirectURI)
		q := redirectURL.Query()
		q.Set("code", authCode.Code)
		if authReq.State != "" {
			q.Set("state", authReq.State)
		}
		redirectURL.RawQuery = q.Encode()

		http.Redirect(w, r, redirectURL.String(), http.StatusFound)
		return
	}

	// Denied
	redirectURL, err := url.Parse(redirectURI)
	if err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Invalid redirect_uri"), apperror.ErrCodeValidation))
		return
	}
	q := redirectURL.Query()
	q.Set("error", "access_denied")
	if state := r.PostForm.Get("state"); state != "" {
		q.Set("state", state)
	}
	redirectURL.RawQuery = q.Encode()
	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}
