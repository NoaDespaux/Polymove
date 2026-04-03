package service

import "errors"

var (
	ErrFirstnameRequired     = errors.New("firstname is required")
	ErrNameRequired          = errors.New("name is required")
	ErrDomainRequired        = errors.New("domain is required")
	ErrOfferIDRequired       = errors.New("offerId is required")
	ErrStudentIDInvalid      = errors.New("studentId must be positive")
	ErrNotificationIDInvalid = errors.New("notificationId must be positive")
)
