package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCSVRepository_FindCountry(t *testing.T) {
	repo := setupTestCSVRepository(t)

	tests := []struct {
		name             string
		ip               string
		expectedLocation Location
		expectedError    error
	}{
		{
			name: "Found existing IP",
			ip:   "8.8.8.8",
			expectedLocation: Location{
				City:    "Mountain View",
				Country: "United States",
			},
		},
		{
			name: "Found another existing IP",
			ip:   "1.1.1.1",
			expectedLocation: Location{
				City:    "Brisbane",
				Country: "Australia",
			},
		},
		{
			name:             "IP not present in CSV",
			ip:               "255.255.255.255",
			expectedLocation: Location{},
			expectedError:    ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc, err := repo.FindCountry(tt.ip)
			if tt.expectedError != nil {
				assert.ErrorIs(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expectedLocation, loc)
		})
	}
}

func setupTestCSVRepository(t *testing.T) *csvRepository {
	t.Helper()
	content := []byte(`8.8.8.8,Mountain View,United States
1.1.1.1,Brisbane,Australia
10.0.0.1,Private,
`)

	dir := t.TempDir()
	csvPath := filepath.Join(dir, "test_ip_data.csv")
	err := os.WriteFile(csvPath, content, 0644)
	require.NoError(t, err)

	repo, err := NewCSVRepository(csvPath)
	require.NoError(t, err)

	return repo
}

func TestNewCSVRepository_Errors(t *testing.T) {
	t.Run("File does not exist", func(t *testing.T) {
		repo, err := NewCSVRepository("non_existent_file.csv")
		assert.Error(t, err)
		assert.Nil(t, repo)
		assert.Contains(t, err.Error(), "failed to open csv file")
	})
}
