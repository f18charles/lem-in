package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

//go:embed index.html
var htmlFile embed.FS

type Room struct {
	Name    string `json:"name"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	IsStart bool   `json:"isStart"`
	IsEnd   bool   `json:"isEnd"`
}

type SimData struct {
	Rooms []Room      `json:"rooms"`
	Edges [][2]string `json:"edges"`
	Moves [][]string  `json:"moves"`
	Ants  int         `json:"ants"`
}

func parseAll(raw string) SimData {
	lines := strings.Split(raw, "\n")

	// Separate file lines from move lines.
	// Move lines start with "L" followed by a digit then "-".
	// Everything else is file content.
	var fileLines []string
	var moves [][]string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Detect a move line: "L<digits>-<room> ..."
		isMove := false
		if strings.HasPrefix(line, "L") && len(line) > 1 {
			rest := line[1:]
			for i, ch := range rest {
				if ch == '-' && i > 0 {
					isMove = true
					break
				}
				if ch < '0' || ch > '9' {
					break
				}
			}
		}
		if isMove {
			moves = append(moves, strings.Fields(line))
		} else {
			fileLines = append(fileLines, line)
		}
	}

	// Parse file lines
	var rooms []Room
	var edges [][2]string
	edgeSet := map[string]bool{}
	ants := 0
	nextIsStart := false
	nextIsEnd := false
	firstLine := true

	for _, line := range fileLines {
		if firstLine {
			firstLine = false
			ants, _ = strconv.Atoi(line)
			continue
		}
		if line == "##start" {
			nextIsStart = true
			continue
		}
		if line == "##end" {
			nextIsEnd = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}

		// Tunnel
		if strings.Contains(line, "-") && !strings.HasPrefix(line, "L") {
			parts := strings.SplitN(line, "-", 2)
			if len(parts) == 2 {
				a, b := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
				key := a + "|" + b
				if a > b {
					key = b + "|" + a
				}
				if !edgeSet[key] {
					edgeSet[key] = true
					edges = append(edges, [2]string{a, b})
				}
			}
			continue
		}

		// Room
		parts := strings.Fields(line)
		if len(parts) == 3 {
			x, xe := strconv.Atoi(parts[1])
			y, ye := strconv.Atoi(parts[2])
			if xe != nil || ye != nil {
				continue
			}
			r := Room{Name: parts[0], X: x, Y: y}
			if nextIsStart {
				r.IsStart = true
				nextIsStart = false
			} else if nextIsEnd {
				r.IsEnd = true
				nextIsEnd = false
			}
			rooms = append(rooms, r)
		}
	}

	if rooms == nil {
		rooms = []Room{}
	}
	if edges == nil {
		edges = [][2]string{}
	}
	if moves == nil {
		moves = [][]string{}
	}

	return SimData{Rooms: rooms, Edges: edges, Moves: moves, Ants: ants}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 10*1024*1024), 10*1024*1024)
	var sb strings.Builder
	for sc.Scan() {
		sb.WriteString(sc.Text())
		sb.WriteString("\n")
	}
	raw := strings.TrimSpace(sb.String())
	if raw == "" {
		fmt.Fprintln(os.Stderr, "error: no input — make sure output.go echoes the file (printFile must not be commented out)")
		os.Exit(1)
	}

	data := parseAll(raw)
	dataJSON, _ := json.Marshal(data)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		content, _ := htmlFile.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html")
		w.Write(content)
	})
	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(dataJSON)
	})

	fmt.Fprintf(os.Stderr, "Visualizer running at %s\n", url)
	fmt.Fprintf(os.Stderr, "Press Ctrl+C to stop.\n")
	openBrowser(url)
	http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
}
