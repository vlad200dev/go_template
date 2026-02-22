package util

import "errors"

var (
	InvalidProfileError = errors.New("invalid profile id")
	ErrProfileNotFound  = errors.New("profile not found")
)
