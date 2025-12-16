package http

import (
	"ip2location-home-assignment/internal/ip2country/service"
	"net/http"

	"github.com/go-chi/render"
)

type Service interface {
	FindCountry(ip string) (service.Location, error)
}

type LocationResponse struct {
	Country string `json:"country"`
	City    string `json:"city"`
}

type Handler struct {
	srv Service
}

func NewHandler(srv Service) *Handler {
	return &Handler{srv: srv}
}

func (h *Handler) FindCountry(w http.ResponseWriter, r *http.Request) {
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, render.M{"error": "ip query parameter is required"})
		return
	}

	location, err := h.srv.FindCountry(ip)
	if err != nil {
		switch err {
		case service.ErrNotValid:
			w.WriteHeader(http.StatusBadRequest)
		case service.ErrNotFound:
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		render.JSON(w, r, render.M{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	render.JSON(w, r, LocationResponse{
		Country: location.Country,
		City:    location.City,
	})
}
