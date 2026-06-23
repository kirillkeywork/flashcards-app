package domain

import "errors"

var (
	ErrDuplicateMutation = errors.New("mutation already processed")
	ErrTombstoneWins     = errors.New("tombstone wins over incoming mutation")
	ErrConflict          = errors.New("concurrent edit conflict detected")
)
