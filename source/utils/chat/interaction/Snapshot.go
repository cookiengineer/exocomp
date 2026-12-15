package interaction

// Snapshot is the part of the native editor that completion policy needs.
// Cursor is a rune offset; adapters convert from their native offsets.
type Snapshot struct {
	Text   string
	Cursor int
}
