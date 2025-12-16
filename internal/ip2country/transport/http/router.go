package http

import "github.com/go-chi/chi/v5"

type Router struct {
	handler *Handler
}

func NewRouter(h *Handler) *Router {
	return &Router{handler: h}
}

func (r *Router) RegisterRoutes(c chi.Router) {
	c.Get("/v1/find-country", r.handler.FindCountry)
}
