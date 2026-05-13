package middleware

import (
	"errors"
	"net/http"

	"github.com/Salih04/go_project/api"
	"github.com/Salih04/go_project/internal/tools"
	log "github.com/sirupsen/logrus"
)

var UnAuthorizedError = errors.New("Invalid username or token")

// This middleware checks whether the user is authorized before accessing protected routes.
// It follows the standard middleware signature:
// takes an http.Handler and returns an http.Handler.
func Authorization(next http.Handler) http.Handler {

	// ResponseWriter:
	// Used to build/send the HTTP response back to the client.

	// Request:
	// Contains incoming request data such as:
	// query params, headers, body, etc.

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Gets username from query parameters.
		// Example:
		// /account/coins?username=salih
		username := r.URL.Query().Get("username")

		// Gets Authorization token from request headers.
		token := r.Header.Get("Authorization")

		// If either username or token is missing,
		// reject the request.
		if username == "" || token == "" {
			log.Error(UnAuthorizedError)
			api.RequestErrorHandler(w, UnAuthorizedError)
			return
		}

		// Creates a new database connection/interface.
		database, err := tools.NewDatabase()
		if err != nil {
			api.InternalErrorHandler(w)
			return
		}

		// Retrieves login details for the provided username.
		loginDetails := (*database).GetUserLoginDetails(username)

		// Checks:
		// 1. Does the user exist?
		// 2. Does the provided token match the stored token?
		if loginDetails == nil || token != (*loginDetails).AuthToken {
			log.Error(UnAuthorizedError)
			api.RequestErrorHandler(w, UnAuthorizedError)
			return
		}

		// If authentication succeeds,
		// continue to the next middleware or endpoint handler.
		next.ServeHTTP(w, r)
	})
}
