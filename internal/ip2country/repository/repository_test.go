package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	csvFile := createDummyCSV(t)

	tests := []struct {
		name          string
		cfg           *Config
		expectedError string
		checkType     func(t *testing.T, r Repository)
	}{
		{
			name: "Dummy Source",
			cfg: &Config{
				Source: "dummy",
			},
			checkType: func(t *testing.T, r Repository) {
				_, ok := r.(*dummyRepository)
				assert.True(t, ok, "expected *dummyRepository")
			},
		},
		{
			name: "CSV Source",
			cfg: &Config{
				Source:  "csv",
				CSVFile: csvFile,
			},
			checkType: func(t *testing.T, r Repository) {
				_, ok := r.(*csvRepository)
				assert.True(t, ok, "expected *csvRepository")
			},
		},
		{
			name: "Unknown Source",
			cfg: &Config{
				Source: "unknown",
			},
			expectedError: "unknown ip2country source: unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, err := New(tt.cfg)

			if tt.expectedError != "" {
				assert.EqualError(t, err, tt.expectedError)
				assert.Nil(t, repo)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, repo)
				if tt.checkType != nil {
					tt.checkType(t, repo)
				}
			}
		})
	}
}

func createDummyCSV(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	csvFile := filepath.Join(tmpDir, "data.csv")
	err := os.WriteFile(csvFile, []byte("8.8.8.8,City,Country"), 0644)
	require.NoError(t, err)
	return csvFile
}
