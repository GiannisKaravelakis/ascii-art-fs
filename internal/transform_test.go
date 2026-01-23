package internal

import (
    "fmt"
    "strings"
    "testing"
)

func TestTransformChar_SimpleTwoChars(t *testing.T) {
    // Prepare a small asciiMap for 'A' and 'B'
    ascii := map[rune][]string{
        'A': {"A0", "A1", "A2", "A3", "A4", "A5", "A6", "A7"},
        'B': {"B0", "B1", "B2", "B3", "B4", "B5", "B6", "B7"},
    }

    out := TransformChar("AB", ascii)

    // Build expected result: for each row i, A{i} then B{i}; rows 0..6 end with '\n', last row without trailing newline
    var sb strings.Builder
    for i := 0; i < 8; i++ {
        sb.WriteString(fmt.Sprintf("A%dB%d", i, i))
        if i != 7 {
            sb.WriteByte('\n')
        }
    }
    expected := sb.String()

    if out != expected {
        t.Fatalf("unexpected output:\nexpected:\n%q\nactual:\n%q", expected, out)
    }
}

func TestTransformChar_SkipMissingChar(t *testing.T) {
    // If a rune is missing from the map it should be skipped without panic
    ascii := map[rune][]string{
        'X': {"X0", "X1", "X2", "X3", "X4", "X5", "X6", "X7"},
    }

    // 'Y' is missing; only 'X' should appear
    out := TransformChar("XY", ascii)

    var sb strings.Builder
    for i := 0; i < 8; i++ {
        sb.WriteString(fmt.Sprintf("X%d", i))
        if i != 7 {
            sb.WriteByte('\n')
        }
    }
    expected := sb.String()

    if out != expected {
        t.Fatalf("unexpected output when skipping missing char:\nexpected:\n%q\nactual:\n%q", expected, out)
    }
}
