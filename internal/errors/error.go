package errors

import "errors"

var (
	ErrFileNotFound = errors.New("file not found")
	ErrInvalidImage = errors.New("invalid image file")
)
