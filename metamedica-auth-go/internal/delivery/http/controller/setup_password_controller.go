package controller

import (
	"context"
	"fmt"
	"net/http"

	"github.com/metamedica/metamedica-auth-go/internal/apperror"
)

type UserServiceForSetup interface {
	SetupPassword(ctx context.Context, email, token, newPassword string) *apperror.AppError
}

type SetupPasswordController struct {
	userService UserServiceForSetup
}

func NewSetupPasswordController(userService UserServiceForSetup) *SetupPasswordController {
	return &SetupPasswordController{userService: userService}
}

func (c *SetupPasswordController) ShowPage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	email := r.URL.Query().Get("email")

	if token == "" || email == "" {
		http.Error(w, "Missing token or email", http.StatusBadRequest)
		return
	}

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Set Password - Metamedica</title>
    <style>
        body { font-family: sans-serif; display: flex; justify-content: center; align-items: center; height: 100vh; background-color: #f0f2f5; }
        .container { background: white; padding: 2rem; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); width: 100%%; max-width: 400px; }
        h2 { margin-top: 0; color: #333; }
        .form-group { margin-bottom: 1rem; }
        label { display: block; margin-bottom: 0.5rem; color: #666; }
        input { width: 100%%; padding: 0.75rem; border: 1px solid #ddd; border-radius: 4px; box-sizing: border-box; }
        button { width: 100%%; padding: 0.75rem; background-color: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 1rem; }
        button:hover { background-color: #0056b3; }
        .error { color: red; margin-bottom: 1rem; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Set Your Password</h2>
        <form action="/setup-password" method="POST">
            <input type="hidden" name="token" value="%s">
            <input type="hidden" name="email" value="%s">
            <div class="form-group">
                <label for="password">New Password</label>
                <input type="password" id="password" name="password" required minlength="8">
            </div>
             <div class="form-group">
                <label for="confirm_password">Confirm Password</label>
                 <input type="password" id="confirm_password" name="confirm_password" required minlength="8">
            </div>
            <button type="submit">Set Password</button>
        </form>
        <script>
            document.querySelector('form').addEventListener('submit', function(e) {
                const p1 = document.getElementById('password').value;
                const p2 = document.getElementById('confirm_password').value;
                if (p1 !== p2) {
                    e.preventDefault();
                    alert('Passwords do not match!');
                }
            });
        </script>
    </div>
</body>
</html>
`, token, email)

	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func (c *SetupPasswordController) Submit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	token := r.FormValue("token")
	email := r.FormValue("email")
	password := r.FormValue("password")

	if token == "" || email == "" || password == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	if err := c.userService.SetupPassword(r.Context(), email, token, password); err != nil {
		// Render error page
		c.renderError(w, err.Error())
		return
	}

	// Success page
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Password Set - Metamedica</title>
    <style>
        body { font-family: sans-serif; display: flex; justify-content: center; align-items: center; height: 100vh; background-color: #f0f2f5; }
        .container { background: white; padding: 2rem; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); text-align: center; }
        h2 { color: #28a745; }
        a { color: #007bff; text-decoration: none; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Password Set Successfully!</h2>
        <p>Your password has been updated.</p>
        <p><a href="http://localhost:5173/login">Go to Login</a></p>
    </div>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func (c *SetupPasswordController) renderError(w http.ResponseWriter, errorMsg string) {
	// Ideally render form again with error, but simple error page is okay for dev tool
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Error - Metamedica</title>
    <style>
        body { font-family: sans-serif; display: flex; justify-content: center; align-items: center; height: 100vh; background-color: #f0f2f5; }
        .container { background: white; padding: 2rem; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); text-align: center; }
        h2 { color: #dc3545; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Error Setting Password</h2>
        <p class="error">%s</p>
        <p><a href="javascript:history.back()">Go Back</a></p>
    </div>
</body>
</html>
`, errorMsg)
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusBadRequest) // Or 500 depending on error, but 400 safe
	w.Write([]byte(html))
}
