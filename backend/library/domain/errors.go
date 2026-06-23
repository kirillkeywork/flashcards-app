package domain

import "errors"

var (
	ErrSetNameBlank  = errors.New("set name must not be blank")
	ErrAllSidesBlank = errors.New("at least one side must have non-blank content")
	ErrSetNotFound   = errors.New("set not found")
	ErrCardNotFound  = errors.New("card not found")
	ErrNotOwned      = errors.New("resource not found") // existence-hiding per AC-14
)
