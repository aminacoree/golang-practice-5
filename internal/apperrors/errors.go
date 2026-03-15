package apperrors

import "errors"

var (
	ErrInvalidQuery      = errors.New("invalid query")
	ErrSameUserRequest   = errors.New("user ids must be different")
	ErrUnsupportedSortBy = errors.New("unsupported order_by field")
)
