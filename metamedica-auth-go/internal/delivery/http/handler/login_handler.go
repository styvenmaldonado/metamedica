package handler

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/gorilla/mux"
	"github.com/metamedica/metamedica-auth-go/internal/apperror"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/controller"
	"github.com/metamedica/metamedica-auth-go/internal/delivery/http/dto"
)

// LoginHandler manages the routing for login-related endpoints.
type LoginHandler struct {
	loginController       *controller.LoginController
	authHandler           *AuthHandler       // Reference to AuthHandler to render login page on failure
	rateLimiterMiddleware mux.MiddlewareFunc // New field for rate limiter middleware
}

// NewLoginHandler creates a new LoginHandler.
func NewLoginHandler(lc *controller.LoginController, ah *AuthHandler, rlMw mux.MiddlewareFunc) *LoginHandler {
	return &LoginHandler{
		loginController:       lc,
		authHandler:           ah,
		rateLimiterMiddleware: rlMw,
	}
}

// RegisterRoutes adds the login endpoints to the router.
func (h *LoginHandler) RegisterRoutes(router *mux.Router) {
	// Apply rate limiting to the /login POST route
	loginPostRouter := router.Methods(http.MethodPost).Subrouter()
	loginPostRouter.Use(h.rateLimiterMiddleware)
	loginPostRouter.HandleFunc("/login", h.HandleLogin)
	loginPostRouter.HandleFunc("/login/mfa", h.HandleMFAChallenge)
	loginPostRouter.HandleFunc("/login/mfa/enroll", h.HandleMFAEnrollment)

	// Register other routes without rate limiting
	router.HandleFunc("/api/v1/auth/login", h.loginController.StartBFFLoginFlow).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/auth/callback", h.loginController.HandleBFFCallback).Methods(http.MethodGet)
	router.HandleFunc("/api/v1/auth/logout", h.loginController.HandleLogout).Methods(http.MethodGet)
}

// HandleLogin processes the login form submission.
func (h *LoginHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to parse form"), apperror.ErrCodeValidation))
		return
	}

	// The original auth request parameters were passed as hidden fields.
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

	username := r.PostForm.Get("username")
	password := r.PostForm.Get("password")

	// Call the controller to handle the logic
	authCode, user, err := h.loginController.HandleLogin(w, r, username, password, authReq)
	if err != nil {
		if err.Code == apperror.ErrCodeMFA && user != nil {
			if sessErr := h.loginController.CreatePreAuthSession(w, user.ID); sessErr != nil {
				h.authHandler.ShowLoginPage(w, authReq, sessErr)
				return
			}
			h.authHandler.ShowMFAChallengePage(w, authReq, nil)
			return
		}

		if err.Code == apperror.ErrCodeMFAEnrollmentRequired && user != nil {
			if sessErr := h.loginController.CreatePreAuthSession(w, user.ID); sessErr != nil {
				h.authHandler.ShowLoginPage(w, authReq, sessErr)
				return
			}
			// Initiate Enrollment
			mfaData, enrollErr := h.loginController.InitiateMFAEnrollment(r.Context(), user.ID)
			if enrollErr != nil {
				h.authHandler.ShowLoginPage(w, authReq, enrollErr)
				return
			}
			h.authHandler.ShowMFASetupPage(w, authReq, mfaData, nil)
			return
		}

		if errors.Is(err, apperror.ErrConsentRequired) {
			redirectURL, _ := url.Parse("/consent")
			q := redirectURL.Query()
			q.Set("client_id", authReq.ClientID)
			q.Set("redirect_uri", authReq.RedirectURI)
			q.Set("response_type", authReq.ResponseType)
			q.Set("scope", authReq.Scope)
			q.Set("state", authReq.State)
			q.Set("code_challenge", authReq.CodeChallenge)
			q.Set("code_challenge_method", authReq.CodeChallengeMethod)
			q.Set("launch", authReq.Launch)
			redirectURL.RawQuery = q.Encode()
			http.Redirect(w, r, redirectURL.String(), http.StatusFound)
			return
		}
		// Login failed, show the login page again with an error message.
		h.authHandler.ShowLoginPage(w, authReq, err)
		return
	}

	// Login successful, redirect to the client's callback URL.
	redirectURL, _ := url.Parse(authCode.RedirectURI)
	q := redirectURL.Query()
	q.Set("code", authCode.Code)
	if authReq.State != "" {
		q.Set("state", authReq.State)
	}
	redirectURL.RawQuery = q.Encode()

	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}

// HandleMFAChallenge processes the MFA code submission.
func (h *LoginHandler) HandleMFAChallenge(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to parse form"), apperror.ErrCodeValidation))
		return
	}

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

	userID, err := h.loginController.GetPreAuthUserID(r)
	if err != nil {
		// Session expired or invalid
		h.authHandler.ShowLoginPage(w, authReq, errors.New("Session expired, please login again"))
		return
	}

	otp := r.PostForm.Get("otp")
	authCode, appErr := h.loginController.HandleLoginMFA(w, r, userID, otp, authReq)
	if appErr != nil {
		// Show MFA page again with error
		h.authHandler.ShowMFAChallengePage(w, authReq, appErr)
		return
	}

	// Success
	h.loginController.ClearPreAuthSession(w)

	// Redirect to callback
	redirectURL, _ := url.Parse(authCode.RedirectURI)
	q := redirectURL.Query()
	q.Set("code", authCode.Code)
	if authReq.State != "" {
		q.Set("state", authReq.State)
	}
	redirectURL.RawQuery = q.Encode()

	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}

// HandleMFAEnrollment processes the MFA enrollment verification.
func (h *LoginHandler) HandleMFAEnrollment(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		apperror.RespondWithError(w, apperror.NewAppError(errors.New("Failed to parse form"), apperror.ErrCodeValidation))
		return
	}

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

	userID, err := h.loginController.GetPreAuthUserID(r)
	if err != nil {
		h.authHandler.ShowLoginPage(w, authReq, errors.New("Session expired during enrollment"))
		return
	}

	// Helper to persist mfa type if needed, but assuming TOTP for now or getting from form
	mfaType := r.PostForm.Get("mfa_type")
	if mfaType == "" {
		mfaType = "TOTP"
	}

	req := &dto.CompleteMFAEnrollmentRequest{
		Type:             mfaType,
		VerificationCode: r.PostForm.Get("verification_code"),
	}

	authCode, appErr := h.loginController.CompleteMFAEnrollment(w, r, userID, req, authReq)
	if appErr != nil {
		mfaData, enrollErr := h.loginController.InitiateMFAEnrollment(r.Context(), userID)
		if enrollErr != nil {
			h.authHandler.ShowLoginPage(w, authReq, enrollErr)
			return
		}
		// Show error message
		h.authHandler.ShowMFASetupPage(w, authReq, mfaData, errors.New("Invalid code. Please scan the new QR code and try again."))
		return
	}

	// Success
	h.loginController.ClearPreAuthSession(w)

	// Redirect to callback
	redirectURL, _ := url.Parse(authCode.RedirectURI)
	q := redirectURL.Query()
	q.Set("code", authCode.Code)
	if authReq.State != "" {
		q.Set("state", authReq.State)
	}
	redirectURL.RawQuery = q.Encode()

	http.Redirect(w, r, redirectURL.String(), http.StatusFound)
}
