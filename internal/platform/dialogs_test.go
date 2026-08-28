package platform

import "testing"

func TestExportFileFiltersAnkiApkg(t *testing.T) {
	for _, kind := range []string{"anki-apkg", "apkg"} {
		filters := ExportFileFilters(kind)
		if len(filters) != 1 {
			t.Fatalf("ExportFileFilters(%q) len = %d, want 1", kind, len(filters))
		}
		if filters[0].Pattern != "*.apkg" {
			t.Fatalf("ExportFileFilters(%q).Pattern = %q, want *.apkg", kind, filters[0].Pattern)
		}
	}
}
