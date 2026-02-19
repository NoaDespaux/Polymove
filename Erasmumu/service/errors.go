package service

import "errors"

var (
	ErrTitleRequired     = errors.New("title is required")
	ErrLinkRequired      = errors.New("link is required")
	ErrCityRequired      = errors.New("city is required")
	ErrDomainRequired    = errors.New("domain is required")
	ErrStartDateRequired = errors.New("startDate is required")
	ErrEndDateRequired   = errors.New("endDate is required")
	ErrSalaryInvalid     = errors.New("salary must be non-negative")
	ErrFilterRequired    = errors.New("domain or city query param is required")
)
