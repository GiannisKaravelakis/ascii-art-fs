package internal

import (
	"os"
	"strings"
	"testing"
)

func TestDictionary_ParseTwoChars(t *testing.T) {
	// Build a small font file for the first two characters in the characters string
	// Each character block is 8 lines of art followed by a separator (empty) line.
	var sb strings.Builder
	// The Dictionary function expects an initial empty line at the start of the file
	sb.WriteString("\n")
	// first character (pos 0 -> ' ')
	for i := 0; i < 8; i++ {
		sb.WriteByte('a')
		sb.WriteByte('0' + byte(i))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")
	// second character (pos 1 -> '!')
	for i := 0; i < 8; i++ {
		sb.WriteByte('b')
		sb.WriteByte('0' + byte(i))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	// write to a temp file and pass the *os.File to Dictionary
	tmp, err := os.CreateTemp("", "font-*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(sb.String()); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	// ensure offset at start
	if _, err := tmp.Seek(0, 0); err != nil {
		t.Fatalf("seek failed: %v", err)
	}

	m, err := Dictionary(tmp)
	if err != nil {
		t.Fatalf("Dictionary returned error: %v", err)
	}

	// first char should be space
	rows, ok := m[' ']
	if !ok {
		t.Fatalf("expected entry for space (first character)")
	}
	if len(rows) != 8 {
		t.Fatalf("expected 8 rows for space, got %d", len(rows))
	}
	if rows[0] != "a0" || rows[7] != "a7" {
		t.Fatalf("unexpected rows for space: %v", rows)
	}

	// second char should be '!'
	rows2, ok := m['!']
	if !ok {
		t.Fatalf("expected entry for '!' (second character)")
	}
	if len(rows2) != 8 {
		t.Fatalf("expected 8 rows for '!', got %d", len(rows2))
	}
	if rows2[0] != "b0" || rows2[7] != "b7" {
		t.Fatalf("unexpected rows for '!': %v", rows2)
	}
}
