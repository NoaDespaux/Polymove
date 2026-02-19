package service

import "errors"

var (
	ErrFirstnameRequired = errors.New("firstname is required")
	ErrNameRequired      = errors.New("name is required")
	ErrDomainRequired    = errors.New("domain is required")
)
