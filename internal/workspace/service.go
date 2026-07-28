package workspace

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrWorkspaceFilesDirUnavailable = errors.New("workspace files directory is unavailable")
	ErrWorkspaceNotConfigured       = errors.New("workspace is not configured")
)

type Service struct {
	current *Workspace
	logger  *slog.Logger
}

func NewService(logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{logger: logger}
}

func (s *Service) CreateDefaultWorkspace(name string) (WorkspaceMetadata, error) {
	s.logActionStarted("create_default_workspace", "", name)
	opened, err := CreateDefaultWorkspace(name)
	if err != nil {
		s.logActionFailed("create_default_workspace", "", name, err)
		return WorkspaceMetadata{}, err
	}

	metadata, err := s.use(opened)
	if err != nil {
		s.logActionFailed("create_default_workspace", "", name, err)
		return WorkspaceMetadata{}, err
	}
	s.logActionSucceeded("create_default_workspace", metadata.Path)
	return metadata, nil
}

func (s *Service) CreateDefaultWorkspaceWithFilesDir(name string, filesDir string) (WorkspaceMetadata, error) {
	s.logActionStarted("create_default_workspace", filesDir, name)
	opened, err := CreateDefaultWorkspaceWithFilesDir(name, filesDir)
	if err != nil {
		s.logActionFailed("create_default_workspace", filesDir, name, err)
		return WorkspaceMetadata{}, err
	}

	metadata, err := s.use(opened)
	if err != nil {
		s.logActionFailed("create_default_workspace", filesDir, name, err)
		return WorkspaceMetadata{}, err
	}
	s.logActionSucceeded("create_default_workspace", metadata.Path)
	return metadata, nil
}

func (s *Service) OpenDefaultWorkspace() (WorkspaceMetadata, error) {
	s.logActionStarted("open_default_workspace", "", "")
	opened, err := OpenDefaultWorkspace()
	if err != nil {
		s.logActionFailed("open_default_workspace", "", "", err)
		return WorkspaceMetadata{}, err
	}

	metadata, err := s.use(opened)
	if err != nil {
		s.logActionFailed("open_default_workspace", "", "", err)
		return WorkspaceMetadata{}, err
	}
	s.logActionSucceeded("open_default_workspace", metadata.Path)
	return metadata, nil
}

func (s *Service) CreateWorkspace(path string, name string) (WorkspaceMetadata, error) {
	s.logActionStarted("create_workspace", path, name)
	opened, err := CreateWorkspace(path, name)
	if err != nil {
		s.logActionFailed("create_workspace", path, name, err)
		return WorkspaceMetadata{}, err
	}

	metadata, err := s.use(opened)
	if err != nil {
		s.logActionFailed("create_workspace", path, name, err)
		return WorkspaceMetadata{}, err
	}
	s.logActionSucceeded("create_workspace", metadata.Path)
	return metadata, nil
}

func (s *Service) OpenWorkspace(path string) (WorkspaceMetadata, error) {
	s.logActionStarted("open_workspace", path, "")
	opened, err := OpenWorkspace(path)
	if err != nil {
		s.logActionFailed("open_workspace", path, "", err)
		return WorkspaceMetadata{}, err
	}

	metadata, err := s.use(opened)
	if err != nil {
		s.logActionFailed("open_workspace", path, "", err)
		return WorkspaceMetadata{}, err
	}
	s.logActionSucceeded("open_workspace", metadata.Path)
	return metadata, nil
}

func (s *Service) Close() error {
	if s.current == nil {
		return nil
	}

	err := s.current.Close()
	s.current = nil
	return err
}

func (s *Service) Current() (*Workspace, error) {
	if s.current == nil {
		return nil, fmt.Errorf("workspace is not open")
	}
	return s.current, nil
}

func (s *Service) use(opened *Workspace) (WorkspaceMetadata, error) {
	metadata, err := opened.Metadata()
	if err != nil {
		_ = opened.Close()
		if errors.Is(err, sql.ErrNoRows) {
			return WorkspaceMetadata{}, ErrWorkspaceNotConfigured
		}
		return WorkspaceMetadata{}, err
	}
	filesInfo, err := os.Stat(metadata.FilesPath)
	if err != nil || !filesInfo.IsDir() {
		_ = opened.Close()
		if err != nil {
			return WorkspaceMetadata{}, fmt.Errorf("%w: %w", ErrWorkspaceFilesDirUnavailable, err)
		}
		return WorkspaceMetadata{}, ErrWorkspaceFilesDirUnavailable
	}

	if err := s.replace(opened); err != nil {
		_ = opened.Close()
		return WorkspaceMetadata{}, err
	}

	return metadata, nil
}

func (s *Service) replace(workspace *Workspace) error {
	if err := s.Close(); err != nil {
		return fmt.Errorf("close current workspace: %w", err)
	}

	s.current = workspace
	return nil
}

func (s *Service) logActionStarted(action string, path string, name string) {
	s.logger.Info("workspace action started", logAttrs(action, path, name, nil)...)
}

func (s *Service) logActionSucceeded(action string, path string) {
	s.logger.Info("workspace action succeeded", logAttrs(action, path, "", nil)...)
}

func (s *Service) logActionFailed(action string, path string, name string, err error) {
	s.logger.Error("workspace action failed", logAttrs(action, path, name, err)...)
}

func logAttrs(action string, path string, name string, err error) []any {
	attrs := []any{
		"action", action,
		"path", pathLogValue(path),
	}
	if strings.TrimSpace(name) != "" {
		attrs = append(attrs, "name_length", len([]rune(strings.TrimSpace(name))))
	}
	if err != nil {
		attrs = append(attrs, "error", redactWorkspaceError(err, path))
	}

	return attrs
}

func pathLogValue(path string) slog.Value {
	if path == "" {
		return slog.GroupValue(slog.String("kind", "default"))
	}

	return slog.GroupValue(
		slog.String("kind", "custom"),
		slog.String("extension", filepath.Ext(path)),
	)
}

func redactWorkspaceError(err error, path string) string {
	message := err.Error()
	if path != "" {
		if absPath, absErr := filepath.Abs(path); absErr == nil {
			message = redactPathAndParents(message, absPath)
		}
		message = redactPathAndParents(message, path)
	}

	return message
}

func redactPathAndParents(message string, path string) string {
	for current := filepath.Clean(path); current != "." && current != string(filepath.Separator); current = filepath.Dir(current) {
		message = strings.ReplaceAll(message, current, "[workspace-path]")
		next := filepath.Dir(current)
		if next == current {
			break
		}
	}

	return message
}
