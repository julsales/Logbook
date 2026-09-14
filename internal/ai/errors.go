package ai

import "errors"

var (
	ErrWildcardBind       = errors.New("ollama must not bind to 0.0.0.0")
	ErrNotOllama          = errors.New("endpoint is not ollama")
	ErrNotReady           = errors.New("ollama runtime is not ready")
	ErrBinaryRejected     = errors.New("ollama binary rejected")
	ErrModelsDirRejected  = errors.New("ollama models dir rejected")
	ErrInstallFailed      = errors.New("ollama engine install failed")
	ErrInstallUnsupported = errors.New("ollama engine is not available on this platform")
)
