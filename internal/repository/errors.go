package repository

import "errors"

var (
	ErrNotFound = errors.New("repository: not found")
	ErrConflict = errors.New("repository: conflict")
	ErrCrate    = errors.New("repository: crate")
	ErrQuery    = errors.New("repository: query")
)
