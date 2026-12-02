package generalchat

import "errors"

var (
	ErrUnknownMode    = errors.New("unknown chat mode")
	ErrEmptyMessage   = errors.New("empty message")
	ErrSendInProgress = errors.New("general chat send already in progress")
	ErrNoConversation = errors.New("general chat conversation not found")
)
