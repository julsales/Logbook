package platform

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func PickObsidianImportFolder(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select Obsidian Vault",
	})
}

func PickWorkspaceFilesFolder(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select Markdown Folder",
	})
}

func PickPDFImportFile(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select PDF",
		Filters: []runtime.FileFilter{{
			DisplayName: "PDF files (*.pdf)",
			Pattern:     "*.pdf",
		}},
	})
}

func PickTXTImportFile(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select Text or Markdown File",
		Filters: []runtime.FileFilter{{
			DisplayName: "Text and Markdown files (*.txt;*.md;*.markdown)",
			Pattern:     "*.txt;*.md;*.markdown",
		}},
	})
}

func PickExportDestination(ctx context.Context, kind string) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.SaveFileDialog(ctx, runtime.SaveDialogOptions{
		Title:   "Export " + kind,
		Filters: ExportFileFilters(kind),
	})
}

// ExportFileFilters returns native save-dialog filters for an export kind.
func ExportFileFilters(kind string) []runtime.FileFilter {
	switch kind {
	case "markdown", "md":
		return []runtime.FileFilter{{DisplayName: "Markdown files (*.md)", Pattern: "*.md"}}
	case "txt", "text":
		return []runtime.FileFilter{{DisplayName: "Text files (*.txt)", Pattern: "*.txt"}}
	case "json":
		return []runtime.FileFilter{{DisplayName: "JSON files (*.json)", Pattern: "*.json"}}
	case "anki-tsv", "anki", "tsv":
		return []runtime.FileFilter{{DisplayName: "Text files (*.txt)", Pattern: "*.txt"}}
	case "anki-apkg", "apkg":
		return []runtime.FileFilter{{DisplayName: "Anki package (*.apkg)", Pattern: "*.apkg"}}
	case "pdf":
		return []runtime.FileFilter{{DisplayName: "PDF files (*.pdf)", Pattern: "*.pdf"}}
	default:
		return nil
	}
}

// PickNotebookExportFolder asks where an exported notebook folder should go.
func PickNotebookExportFolder(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}

	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{
		Title:                "Export Notebook To",
		CanCreateDirectories: true,
	})
}
