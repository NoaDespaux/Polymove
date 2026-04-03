package service

import "errors"

var (
	ErrInvalidLimit       = errors.New("limit must be greater than 0")
	ErrCityRequired       = errors.New("city is required")
	ErrDomainRequired     = errors.New("domain is required")
	ErrNameRequired       = errors.New("name is required")
	ErrSourceRequired     = errors.New("source is required")
	ErrDateRequired       = errors.New("date is required")
	ErrCountryRequired    = errors.New("country is required")
	ErrIDRequired         = errors.New("id is required")
	ErrOfferEventRequired = errors.New("offer event is required")
)
