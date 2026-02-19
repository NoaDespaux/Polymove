package repository

import "errors"

var (
	ErrNotFound         = errors.New("not found")
	ErrNoFieldsToUpdate = errors.New("no fields to update")
	ErrInvalidID        = errors.New("invalid id")
)
