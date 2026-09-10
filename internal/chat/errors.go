package chat

import "errors"

var (
	ErrUnknownMode        = errors.New("unknown chat mode")
	ErrEmptyMessage       = errors.New("empty message")
	ErrUnknownAction      = errors.New("unknown chat action")
	ErrStudyToolsNotReady = errors.New("chat study tools are not ready")
	ErrAlreadyConfirmed   = errors.New("flashcard draft already confirmed")
)
