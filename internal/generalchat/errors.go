package generalchat

import "errors"

var (
	ErrUnknownMode  = errors.New("unknown chat mode")
	ErrEmptyMessage = errors.New("empty message")
)
