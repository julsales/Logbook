package rag

import (
	"strings"
	"testing"
)

func TestChunk_headingAndTwoParagraphsProducesMultipleChunks(t *testing.T) {
	body := "# Introduction\n\nFirst paragraph about cells.\n\nSecond paragraph about mitochondria."

	chunks := Chunk(body)
	if len(chunks) <= 1 {
		t.Fatalf("Chunk() len = %d, want > 1", len(chunks))
	}

	second := Chunk(body)
	if len(second) != len(chunks) {
		t.Fatalf("Chunk() lengths differ across calls: %d vs %d", len(chunks), len(second))
	}
	for i := range chunks {
		if chunks[i] != second[i] {
			t.Fatalf("Chunk() chunk[%d] = %q, second call = %q", i, chunks[i], second[i])
		}
	}
}

func TestChunk_splitsLongBlocksWithoutDroppingTail(t *testing.T) {
	longParagraph := strings.Repeat("α", 850)
	body := longParagraph + "\n\nTail paragraph token."

	chunks := Chunk(body)
	if len(chunks) < 2 {
		t.Fatalf("Chunk() len = %d, want >= 2", len(chunks))
	}

	combined := strings.Join(chunks, "")
	if !strings.Contains(combined, "Tail paragraph token.") {
		t.Fatalf("Chunk() dropped tail text; combined = %q", combined)
	}
}
