package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

var r *chi.Mux

func RegisterRoutes(handler *Handler) *chi.Mux {
	r = chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", handler.health)
		r.Route("/users", func(r chi.Router) {
			r.Post("/", handler.createUser)
		})
		r.Route("/projects", func(r chi.Router) {
			r.Post("/", handler.createProject)
			r.Get("/", handler.listProjects)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", handler.getProject)
				r.Put("/", handler.updateProject)
				r.Delete("/", handler.deleteProject)
			})
		})
	})


	return r
}

func Start(addr string) error {
	return http.ListenAndServe(addr, r)
}
