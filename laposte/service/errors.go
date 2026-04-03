package service

import "errors"

var (
	ErrDomainRequired   = errors.New("domain is required")
	ErrContactRequired  = errors.New("contact is required")
	ErrInvalidChannel   = errors.New("channel must be one of: discord, email")
	ErrStudentIDInvalid = errors.New("studentId must be positive")
	ErrOfferIDRequired  = errors.New("offerId is required")
)
