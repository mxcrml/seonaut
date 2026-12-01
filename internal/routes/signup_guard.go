package routes

// Astralrank: wraps the sign up handlers with the signup policy.

import (
	"net/http"

	"github.com/stjudewashere/seonaut/internal/services"
)

// signupGuard lets the request reach the sign up handler only when the policy
// allows a new account. Otherwise it redirects to the sign in page.
func signupGuard(policy *services.SignupPolicy, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !policy.Allowed() {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}
