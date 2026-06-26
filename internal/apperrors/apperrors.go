package apperrors

import "errors"

var (
	ErrInternal        = errors.New("internal error")
	ErrEncodingFailed  = errors.New("encoding response failed")
	ErrDecodingFailed  = errors.New("decoding request failed")
	ErrNotFound        = errors.New("not found")
	ErrAlreadyExists   = errors.New("already exists")
	ErrCreationFailed  = errors.New("creation failed")
	ErrRequestTimeout  = errors.New("request timeout")
	ErrRequestCanceled = errors.New("request canceled")
	ErrInvalidInput    = errors.New("invalid input")
	ErrInvalidURL      = errors.New("invalid URL")
)
