package interaction

// Edit replaces the rune range [Start, End) with Text and moves Cursor to the
// position after the inserted text.
type Edit struct {
	Start  int
	End    int
	Text   string
	Cursor int
}
