package tty

import "testing"

func TestFromHex(t *testing.T) {

	color, err := ColorFromHex("#fab283")

	if err == nil {
		if color.Hex() != "#fab283" {
			t.Errorf("Expected #fab283, got %s", color.Hex())
		}
	} else {
		t.Errorf("Expected nil, got %v", err)
	}

}

func TestStringWidth(t *testing.T) {

	if StringWidth("abc") != 3 {
		t.Errorf("Expected 3, got %d", StringWidth("abc"))
	}

	if StringWidth("界") != 2 {
		t.Errorf("Expected 2, got %d", StringWidth("界"))
	}

}

func TestBufferWriteString(t *testing.T) {

	buffer := NewBuffer(8, 1)
	style := NewStyle(ColorFromInts(255, 255, 255, 255), ColorFromInts(0, 0, 0, 255))

	buffer.WriteString(0, 0, "hello", style)

	if buffer.Get(0, 0).Text != "h" {
		t.Errorf("Expected h, got %s", buffer.Get(0, 0).Text)
	}

	if buffer.Get(4, 0).Text != "o" {
		t.Errorf("Expected o, got %s", buffer.Get(4, 0).Text)
	}

}

func TestActivityFrames(t *testing.T) {

	activity := NewActivity(ColorFromInts(250, 178, 131, 255), ColorFromInts(10, 10, 10, 255))
	frames := activity.Frames(4)

	if len(frames) == 0 {
		t.Errorf("Expected activity frames")
	}

	if StringWidth(frames[0]) != 4 {
		t.Errorf("Expected 4 cells, got %d", StringWidth(frames[0]))
	}

}

func TestBuffer_OverwritesWideCells(t *testing.T) {

	buffer := NewBuffer(6, 1)
	buffer.Clear(Style{})
	buffer.WriteString(0, 0, "界a", Style{})

	if buffer.Get(0, 0).Text != "界" || buffer.Get(1, 0).Width != 0 {
		t.Fatalf("Expected a wide cell with a continuation cell, got %+v and %+v", buffer.Get(0, 0), buffer.Get(1, 0))
	}

	buffer.Set(1, 0, "x", Style{})

	if buffer.Get(0, 0).Text != " " || buffer.Get(0, 0).Width != 1 {
		t.Errorf("Expected wide base cell to be cleared, got %+v", buffer.Get(0, 0))
	}

	if buffer.Get(1, 0).Text != "x" || buffer.Get(1, 0).Width != 1 {
		t.Errorf("Expected narrow cell at overwritten position, got %+v", buffer.Get(1, 0))
	}

}

func TestBuffer_AttachesCombiningMarksToBaseCell(t *testing.T) {

	buffer := NewBuffer(4, 1)
	buffer.Clear(Style{})
	buffer.WriteString(0, 0, "界\u0301", Style{})

	if buffer.Get(0, 0).Text != "界\u0301" {
		t.Errorf("Expected combining mark on wide base cell, got %q", buffer.Get(0, 0).Text)
	}

	if buffer.Get(1, 0).Width != 0 {
		t.Errorf("Expected continuation cell to remain width 0, got %+v", buffer.Get(1, 0))
	}

}
