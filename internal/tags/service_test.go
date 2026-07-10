package tags

import (
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func TestCreateTagReusesExistingName(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	first, err := service.Create("biology")
	if err != nil {
		t.Fatalf("Create() first error = %v", err)
	}
	second, err := service.Create("biology")
	if err != nil {
		t.Fatalf("Create() second error = %v", err)
	}

	if first.ID != second.ID {
		t.Fatalf("first.ID = %d, second.ID = %d, want same tag", first.ID, second.ID)
	}
	if first.Name != "biology" {
		t.Fatalf("first.Name = %q, want %q", first.Name, "biology")
	}
}

func TestAttachListAndDetachTagsForNote(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	noteService := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	tagService := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	note, err := noteService.Create("Mitochondria", "ATP powers the cell.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	tag, err := tagService.Create("biology")
	if err != nil {
		t.Fatalf("Create() tag error = %v", err)
	}

	if err := tagService.Attach(note.ID, tag.ID); err != nil {
		t.Fatalf("Attach() error = %v", err)
	}

	tagsForNote, err := tagService.ListForNote(note.ID)
	if err != nil {
		t.Fatalf("ListForNote() error = %v", err)
	}
	if len(tagsForNote) != 1 {
		t.Fatalf("len(tagsForNote) = %d, want %d", len(tagsForNote), 1)
	}
	if tagsForNote[0].Name != "biology" {
		t.Fatalf("tagsForNote[0].Name = %q, want %q", tagsForNote[0].Name, "biology")
	}

	if err := tagService.Detach(note.ID, tag.ID); err != nil {
		t.Fatalf("Detach() error = %v", err)
	}
	tagsForNote, err = tagService.ListForNote(note.ID)
	if err != nil {
		t.Fatalf("ListForNote() after detach error = %v", err)
	}
	if len(tagsForNote) != 0 {
		t.Fatalf("len(tagsForNote) after detach = %d, want %d", len(tagsForNote), 0)
	}
}

func TestSyncBodyTagsCreatesTagsFromHashtags(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	noteService := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	tagService := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	note, err := noteService.Create("Cell Notes", "ATP powers #biology cells.\n\n## Enzymes\n\nProteins act as #chemistry catalysts.\n\n```md\n#nope\n```")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	tags, err := tagService.SyncBodyTags(note.ID, "ATP powers #biology cells.\n\n## Enzymes\n\nProteins act as #chemistry catalysts.\n\n```md\n#nope\n```")
	if err != nil {
		t.Fatalf("SyncBodyTags() error = %v", err)
	}

	if len(tags) != 2 {
		t.Fatalf("len(tags) = %d, want %d", len(tags), 2)
	}
	names := map[string]bool{}
	for _, tag := range tags {
		names[tag.Name] = true
	}
	if !names["biology"] {
		t.Fatal("tag 'biology' not found")
	}
	if !names["chemistry"] {
		t.Fatal("tag 'chemistry' not found")
	}
}

func TestSyncBodyTagsIgnoresHeadingsAndCodeFences(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	noteService := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	tagService := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	note, err := noteService.Create("Test", "# Heading\n## Subheading\n```\n#code\n```\nReal #tag")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	tags, err := tagService.SyncBodyTags(note.ID, "# Heading\n## Subheading\n```\n#code\n```\nReal #tag")
	if err != nil {
		t.Fatalf("SyncBodyTags() error = %v", err)
	}

	if len(tags) != 1 {
		t.Fatalf("len(tags) = %d, want %d", len(tags), 1)
	}
	if tags[0].Name != "tag" {
		t.Fatalf("tags[0].Name = %q, want %q", tags[0].Name, "tag")
	}
}

func TestSyncBodyTagsSupportsHierarchicalTags(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	noteService := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	tagService := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	note, err := noteService.Create("Test", "See #biology/cells for details.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	tags, err := tagService.SyncBodyTags(note.ID, "See #biology/cells for details.")
	if err != nil {
		t.Fatalf("SyncBodyTags() error = %v", err)
	}

	if len(tags) != 1 {
		t.Fatalf("len(tags) = %d, want %d", len(tags), 1)
	}
	if tags[0].Name != "biology/cells" {
		t.Fatalf("tags[0].Name = %q, want %q", tags[0].Name, "biology/cells")
	}
}
