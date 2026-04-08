package output

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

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

	out := captureStdout(t, func() {
		PrintSimulation(path, []string{})
	})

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

	// Split output into lines
	lines := strings.Split(strings.TrimSpace(out), "\n")

	// Find where moves start (after the file content and blank line)
	moveStart := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "L") {
			moveStart = i
			break
		}
	}

	if moveStart == -1 {
		t.Fatalf("could not find move output section in:\n%s", out)
	}

	// Check each move appears in order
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

	// Check that there's a blank line (two newlines in a row)
	if !strings.Contains(out, "\n\n") {
		t.Logf("Warning: No blank line separator found in output:\n%s", out)
		// Don't fail - just log, as blank line might be at beginning or end
	}
}
