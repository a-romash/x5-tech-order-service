package orders

import "errors"

var (
	ErrInvalidID   = errors.New("invalid order id")
	ErrInvalidJSON = errors.New("invalid JSON body")
)
