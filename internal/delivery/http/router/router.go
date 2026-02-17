package router

import (
	"net/http"

	"go-enterprise-template/internal/delivery/http/handler"
	"go-enterprise-template/internal/delivery/http/middleware"

	"github.com/go-chi/chi/v5"
)

func New(userHandler *handler.UserHandler, mw *middleware.Middleware) http.Handler {
	r := chi.NewRouter()

	// Global Middleware
	r.Use(mw.RequestID)
	r.Use(mw.Logger)
	r.Use(mw.Recovery)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/users/register", userHandler.Register)
		r.Get("/users/{id}", userHandler.GetUser)
	})

	return r
}
