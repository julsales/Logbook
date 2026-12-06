package notes

import (
	"reflect"
	"testing"
)

func TestFileStatusFieldsUseDomainType(t *testing.T) {
	fileStatusType := reflect.TypeOf(FileStatus(""))

	for _, test := range []struct {
		name      string
		modelType reflect.Type
	}{
		{name: "Note", modelType: reflect.TypeOf(Note{})},
		{name: "Summary", modelType: reflect.TypeOf(Summary{})},
	} {
		t.Run(test.name, func(t *testing.T) {
			field, ok := test.modelType.FieldByName("FileStatus")
			if !ok {
				t.Fatal("FileStatus field is missing")
			}
			if field.Type != fileStatusType {
				t.Fatalf("FileStatus type = %v, want %v", field.Type, fileStatusType)
			}
		})
	}
}

func TestUniqueIDsKeepsTheFirstOrder(t *testing.T) {
	got := UniqueIDs([]int64{3, 1, 3, 2, 1})
	if len(got) != 3 || got[0] != 3 || got[1] != 1 || got[2] != 2 {
		t.Fatalf("UniqueIDs() = %v, want [3 1 2]", got)
	}
}
