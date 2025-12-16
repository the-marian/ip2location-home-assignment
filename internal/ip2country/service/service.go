package service

import (
	"errors"
	"ip2location-home-assignment/internal/ip2country/repository"
	"net"
)

var (
	ErrNotFound = errors.New("ip not found")
	ErrNotValid = errors.New("ip not valid")
)

type Location struct {
	Country string
	City    string
}

type IP2CountryRepo interface {
	FindCountry(ip string) (repository.Location, error)
}

type service struct {
	ip2CountryRepo IP2CountryRepo
}

func NewService(ip2CountryRepo IP2CountryRepo) *service {
	return &service{ip2CountryRepo: ip2CountryRepo}
}

func (s *service) FindCountry(ip string) (Location, error) {
	if !isValidIP(ip) {
		return Location{}, ErrNotValid
	}

	loc, err := s.ip2CountryRepo.FindCountry(ip)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return Location{}, ErrNotFound
		}
		return Location{}, err
	}

	return Location{
		Country: loc.Country,
		City:    loc.City,
	}, nil
}

func isValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}
