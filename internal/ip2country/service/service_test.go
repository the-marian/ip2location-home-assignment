package service

import (
	"errors"
	"ip2location-home-assignment/internal/ip2country/repository"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestService_FindCountry(t *testing.T) {
	tests := []struct {
		name             string
		ip               string
		mockSetup        func(*MockIP2CountryRepo)
		expectedLocation Location
		expectedError    error
	}{
		{
			name: "Success",
			ip:   "8.8.8.8",
			mockSetup: func(m *MockIP2CountryRepo) {
				m.EXPECT().FindCountry("8.8.8.8").Return(repository.Location{
					Country: "USA",
					City:    "Mountain View",
				}, nil)
			},
			expectedLocation: Location{
				Country: "USA",
				City:    "Mountain View",
			},
			expectedError: nil,
		},
		{
			name:             "Invalid IP",
			ip:               "invalid-ip",
			mockSetup:        func(m *MockIP2CountryRepo) {},
			expectedLocation: Location{},
			expectedError:    ErrNotValid,
		},
		{
			name: "IP Not Found",
			ip:   "8.8.4.4",
			mockSetup: func(m *MockIP2CountryRepo) {
				m.EXPECT().FindCountry("8.8.4.4").Return(repository.Location{}, repository.ErrNotFound)
			},
			expectedLocation: Location{},
			expectedError:    ErrNotFound,
		},
		{
			name: "Error from repository",
			ip:   "1.2.3.4",
			mockSetup: func(m *MockIP2CountryRepo) {
				m.EXPECT().FindCountry("1.2.3.4").Return(repository.Location{}, errors.New("db error"))
			},
			expectedLocation: Location{},
			expectedError:    errors.New("db error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := NewMockIP2CountryRepo(t)
			tt.mockSetup(mockRepo)

			srv := NewService(mockRepo)
			gotLocation, err := srv.FindCountry(tt.ip)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectedLocation, gotLocation)
		})
	}
}
