package validity

import "testing"

func TestShippedClassifierLoadsOrIsAbsent(t *testing.T) {
	if _, err := Shipped(); err != nil {
		t.Fatalf("shipped classifier does not load: %v", err)
	}
}
