package tags

import (
	"fmt"
	"regexp"
	"strings"

	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces}
}

var bodyTagPattern = regexp.MustCompile(`(?:^|[\s(])#([A-Za-z][\w/-]*)`)

func (s *Service) SyncBodyTags(noteID int64, body string) ([]Tag, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())
	extracted := extractHashtags(body)

	existingTags, err := repo.listForNote(noteID)
	if err != nil {
		return nil, err
	}
	existingNames := make(map[string]bool, len(existingTags))
	for _, tag := range existingTags {
		existingNames[tag.Name] = true
	}

	for _, name := range extracted {
		if existingNames[name] {
			continue
		}
		tag, createErr := repo.create(name)
		if createErr != nil {
			return nil, createErr
		}
		if attachErr := repo.attach(noteID, tag.ID); attachErr != nil {
			return nil, attachErr
		}
		existingNames[name] = true
	}

	return repo.listForNote(noteID)
}

func (s *Service) Create(name string) (Tag, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Tag{}, err
	}
	return newRepository(current.DB()).create(name)
}

func (s *Service) List() ([]Tag, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).list()
}

func (s *Service) Attach(noteID int64, tagID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).attach(noteID, tagID)
}

func (s *Service) Detach(noteID int64, tagID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).detach(noteID, tagID)
}

func (s *Service) ListForNote(noteID int64) ([]Tag, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listForNote(noteID)
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	return current, nil
}

func extractHashtags(body string) []string {
	inFence := false
	seen := make(map[string]bool)
	var tags []string

	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}

		matches := bodyTagPattern.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			name := match[1]
			if seen[name] {
				continue
			}
			seen[name] = true
			tags = append(tags, name)
		}
	}

	return tags
}
