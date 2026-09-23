package platform

import (
	"bytes"
	"strings"
	"testing"
)

func TestPackagingSmokeRequested(t *testing.T) {
	t.Setenv(PackagingSmokeEnv, "")
	if PackagingSmokeRequested() {
		t.Fatal("empty env should not request packaging smoke")
	}
	t.Setenv(PackagingSmokeEnv, "1")
	if !PackagingSmokeRequested() {
		t.Fatal("LOGBOOK_PACKAGING_SMOKE=1 should request packaging smoke")
	}
}

func TestRunPackagingSmokeWritesOK(t *testing.T) {
	var buf bytes.Buffer
	if err := RunPackagingSmoke(&buf); err != nil {
		t.Fatalf("RunPackagingSmoke() error = %v", err)
	}
	if !strings.Contains(buf.String(), "logbook packaging smoke ok") {
		t.Fatalf("output = %q, want success line", buf.String())
	}
}
