package parser

import (
	"os"
	"testing"
)

func TestParseInput_Basic(t *testing.T) {
	input := `3
##start
A 0 0
B 1 1
##end
C 2 2
A-B
B-C
`

	// create temp file
	tmpFile, err := os.CreateTemp("", "lem_in_test_*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(input)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	// run parser
	n, err := ParseInput(tmpFile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// assertions
	if n.Ants != 3 {
		t.Errorf("expected 3 ants, got %d", n.Ants)
	}

	if n.StartRoom == nil || n.StartRoom.Name != "A" {
		t.Errorf("expected start room A, got %+v", n.StartRoom)
	}

	if n.EndRoom == nil || n.EndRoom.Name != "C" {
		t.Errorf("expected end room C, got %+v", n.EndRoom)
	}

	if len(n.Rooms) != 3 {
		t.Errorf("expected 3 rooms, got %d", len(n.Rooms))
	}

	// check tunnels
	if len(n.Tunnels["A"]) != 1 || n.Tunnels["A"][0].Name != "B" {
		t.Errorf("A should connect to B")
	}

	if len(n.Tunnels["B"]) != 2 {
		t.Errorf("B should have 2 connections")
	}
}

func TestParseInput_MixedOrder(t *testing.T) {
	input := `3
B 1 1
##start
A 0 0
##end
C 2 2
D 3 3
A-B
B-C
C-D
`

	tmpFile, err := os.CreateTemp("", "lem_in_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(input)
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	n, err := ParseInput(tmpFile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n.StartRoom.Name != "A" {
		t.Errorf("wrong start room")
	}

	if n.EndRoom.Name != "C" {
		t.Errorf("wrong end room")
	}

	if len(n.Rooms) != 4 {
		t.Errorf("expected 4 rooms, got %d", len(n.Rooms))
	}
}

func TestParseInput_InvalidTunnel(t *testing.T) {
	input := `3
##start
A 0 0
##end
B 1 1
A-C
`

	tmpFile, err := os.CreateTemp("", "lem_in_test_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(input)
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	_, err = ParseInput(tmpFile.Name())
	if err == nil {
		t.Errorf("expected error for invalid tunnel, got nil")
	}
}
