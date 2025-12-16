package http

import (
	"errors"
	"ip2location-home-assignment/internal/ip2country/service"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func TestHandler_FindCountry(t *testing.T) {
	tests := []struct {
		name           string
		ip             string
		mockSetup      func(*MockService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "happy path",
			ip:   "8.8.8.8",
			mockSetup: func(m *MockService) {
				m.EXPECT().FindCountry("8.8.8.8").Return(service.Location{
					Country: "USA",
					City:    "Mountain View",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"country":"USA","city":"Mountain View"}`,
		},
		{
			name: "invalid IP",
			ip:   "invalid-ip",
			mockSetup: func(m *MockService) {
				m.EXPECT().FindCountry("invalid-ip").Return(service.Location{}, service.ErrNotValid)
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"ip not valid"}`,
		},
		{
			name: "IP not found",
			ip:   "1.2.3.4",
			mockSetup: func(m *MockService) {
				m.EXPECT().FindCountry("1.2.3.4").Return(service.Location{}, service.ErrNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `{"error":"ip not found"}`,
		},
		{
			name: "internal error",
			ip:   "8.8.8.8",
			mockSetup: func(m *MockService) {
				m.EXPECT().FindCountry("8.8.8.8").Return(service.Location{}, errors.New("unexpected error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"unexpected error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := NewMockService(t)
			tt.mockSetup(srv)

			handler := NewHandler(srv)
			r := chi.NewRouter()
			r.Get("/find-country", handler.FindCountry)

			req := httptest.NewRequest("GET", "/find-country?ip="+tt.ip, nil)
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.JSONEq(t, tt.expectedBody, w.Body.String())
		})
	}
}
