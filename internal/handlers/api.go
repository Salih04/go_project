package handlers

import (
	appmiddleware "github.com/Salih04/go_project/internal/middleware"
	"github.com/go-chi/chi/v5"
	chimiddle "github.com/go-chi/chi/v5/middleware"
)

// If we started with lower letter then the function becomes private just for this Handlers folder
func Handler(r *chi.Mux) { // Starts with capital letter: The func. can be imported in other packages.
	// Global middleware
	r.Use(chimiddle.StripSlashes) // To all endpoints we make this func. will make sure that trailing slashes will always be ignored. Otherwise we get a 404 error.

	r.Route("/account", func(router chi.Router) {

		// Middleware for /account route
		router.Use(appmiddleware.Authorization) // Every request which wants to access an endpoint starting with /account has to pass through this authorization function first.
		router.Get("/coins", GetCoinBalance)
	})
}
