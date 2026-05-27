package domain

import "errors"

var (
	ErrProductExists   = errors.New("product already exists")
	ErrProductNotFound = errors.New("product not found")
	ErrNotFound        = errors.New("resource not found")
)
