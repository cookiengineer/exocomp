package tty

import "os"
import "sync"
import "testing"

func TestScreen_FlushRepositionsChangedCells(t *testing.T) {

	file, err := os.CreateTemp(t.TempDir(), "screen-output")

	if err != nil {
		t.Fatalf("Expected temp file, got %v", err)
	}

	defer file.Close()

	terminal := &Terminal{
		Output:  file,
		Profile: ProfileMono,
		mutex:   &sync.Mutex{},
	}

	screen := NewScreen(terminal, 10, 2)
	screen.buffer.Clear(Style{})
	screen.buffer.WriteString(0, 0, "| a | b |", Style{})

	if err := screen.Flush(); err != nil {
		t.Fatalf("Expected flush to succeed, got %v", err)
	}

	screen.buffer.Clear(Style{})
	screen.buffer.WriteString(0, 0, "   table", Style{})

	if err := screen.Flush(); err != nil {
		t.Fatalf("Expected flush to succeed, got %v", err)
	}

	content, err := os.ReadFile(file.Name())

	if err != nil {
		t.Fatalf("Expected screen output, got %v", err)
	}

	output := string(content)

	if len(output) == 0 {
		t.Fatalf("Expected screen flush output")
	}

	// Every changed cell must be explicitly positioned so stale border/pipes cannot remain after scrolling.
	positioned := 0

	for index := 0; index+1 < len(output); index++ {

		if output[index] == '\033' && output[index+1] == '[' && index+2 < len(output) && output[index+2] == '1' {
			positioned++
		}

	}

	if positioned < 2 {
		t.Errorf("Expected explicit cursor positions in flush output, got %q", output)
	}

}
