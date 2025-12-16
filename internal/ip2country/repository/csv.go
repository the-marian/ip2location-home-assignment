package repository

import (
	"encoding/csv"
	"fmt"
	"os"
)

type csvRepository struct {
	data map[string]Location
}

func NewCSVRepository(filePath string) (*csvRepository, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open csv file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read csv file: %w", err)
	}

	data := make(map[string]Location)
	for _, record := range records {
		// format: ip,city,country
		if len(record) >= 3 {
			data[record[0]] = Location{
				City:    record[1],
				Country: record[2],
			}
		}
	}

	return &csvRepository{data: data}, nil
}

func (r *csvRepository) FindCountry(ip string) (Location, error) {
	if val, ok := r.data[ip]; ok {
		return val, nil
	}
	return Location{}, ErrNotFound
}
