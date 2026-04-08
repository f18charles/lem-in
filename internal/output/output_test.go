package output

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout redirects os.Stdout and returns everything printed during fn().
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	old := os.Stdout
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("io.Copy: %v", err)
	}
	r.Close()
	return buf.String()
}

// writeTempFile creates a temp file with content and returns its path.
func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "lem_in_output_test_*.txt")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		t.Fatalf("WriteString: %v", err)
	}
	f.Close()
	return f.Name()
}

// ============================================================
// printOutput (internal — tested via PrintSimulation)
// ============================================================

func TestPrintSimulation_PrintsMoves(t *testing.T) {
	path := writeTempFile(t, "3\n##start\nA 0 0\n##end\nB 1 1\nA-B\n")
	defer os.Remove(path)

	moves := []string{"L1-B", "L2-B L3-B"}
	out := captureStdout(t, func() {
		PrintSimulation(path, moves)
	})

	for _, move := range moves {
		if !strings.Contains(out, move) {
			t.Errorf("expected output to contain %q, got:\n%s", move, out)
		}
	}
}

func TestPrintSimulation_PrintsFileContents(t *testing.T) {
	fileContent := "5\n##start\nA 0 0\n##end\nB 1 1\nA-B\n"
	path := writeTempFile(t, fileContent)
	defer os.Remove(path)

	out := captureStdout(t, func() {
		PrintSimulation(path, []string{"L1-B"})
	})

	if !strings.Contains(out, "##start") {
		t.Errorf("expected file contents in output, got:\n%s", out)
	}
	if !strings.Contains(out, "##end") {
		t.Errorf("expected file contents in output, got:\n%s", out)
	}
}

func TestPrintSimulation_EmptyMoves(t *testing.T) {
	path := writeTempFile(t, "1\n##start\nA 0 0\n##end\nB 1 1\nA-B\n")
	defer os.Remove(path)

	// should not panic with empty moves
	out := captureStdout(t, func() {
		PrintSimulation(path, []string{})
	})

	// file content should still be printed
	if !strings.Contains(out, "##start") {
		t.Errorf("expected file content even with empty moves, got:\n%s", out)
	}
}

func TestPrintSimulation_MovesInOrder(t *testing.T) {
	path := writeTempFile(t, "3\n##start\nA 0 0\n##end\nB 1 1\nA-B")
	defer os.Remove(path)

	moves := []string{"L1-A", "L1-B L2-A", "L2-B L3-A", "L3-B"}
	out := captureStdout(t, func() {
		PrintSimulation(path, moves)
	})

	lines := strings.Split(out, "\n")

	// Find the LAST blank line — it separates file content from moves
	moveStart := -1
	for i := len(lines) - 1; i >= 0; i-- {
		if lines[i] == "" {
			moveStart = i + 1
			break
		}
	}
	if moveStart == -1 || moveStart >= len(lines) {
		t.Fatalf("could not find move output section in:\n%s", out)
	}

	for j, move := range moves {
		lineIdx := moveStart + j
		if lineIdx >= len(lines) {
			t.Fatalf("missing move %d in output", j)
		}
		if lines[lineIdx] != move {
			t.Errorf("move %d: expected %q, got %q", j, move, lines[lineIdx])
		}
	}
}

func TestPrintSimulation_NonExistentFile_DoesNotPanic(t *testing.T) {
	// printFile silently swallows read errors; PrintSimulation should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("PrintSimulation panicked on missing file: %v", r)
		}
	}()

	captureStdout(t, func() {
		PrintSimulation("/tmp/this_file_does_not_exist_lem_in_output.txt", []string{"L1-end"})
	})
}

func TestPrintSimulation_SingleMove(t *testing.T) {
	path := writeTempFile(t, "1\n##start\nA 0 0\n##end\nB 1 1\nA-B\n")
	defer os.Remove(path)

	out := captureStdout(t, func() {
		PrintSimulation(path, []string{"L1-B"})
	})

	if !strings.Contains(out, "L1-B") {
		t.Errorf("expected L1-B in output, got:\n%s", out)
	}
}

func TestPrintSimulation_ManyMoves(t *testing.T) {
	path := writeTempFile(t, "10\n##start\nA 0 0\n##end\nB 1 1\nA-B\n")
	defer os.Remove(path)

	moves := make([]string, 20)
	for i := range moves {
		moves[i] = fmt.Sprintf("L%d-B", i+1)
	}

	out := captureStdout(t, func() {
		PrintSimulation(path, moves)
	})

	for _, move := range moves {
		if !strings.Contains(out, move) {
			t.Errorf("expected %q in output", move)
		}
	}
}

func TestPrintSimulation_BlankLineSeparatesFileAndMoves(t *testing.T) {
	path := writeTempFile(t, "1\n##start\nA 0 0\n##end\nB 1 1\nA-B\n")
	defer os.Remove(path)

	out := captureStdout(t, func() {
		PrintSimulation(path, []string{"L1-B"})
	})

	// There should be a blank line between file content and moves
	if !strings.Contains(out, "\n\n") {
		t.Errorf("expected blank line separator between file and moves, got:\n%s", out)
	}
}
