package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/testing/dbtest"
)

type staticWorkspaceProvider struct {
	workspace *dbtest.WorkspaceFixture
}

func (p staticWorkspaceProvider) Current() (*dbtest.WorkspaceFixture, error) {
	return p.workspace, nil
}