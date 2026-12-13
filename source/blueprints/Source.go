package blueprints

// Source describes where a blueprint definition was loaded from.
type Source string

const (
	SourceBuiltin Source = "builtin"
	SourceProject Source = "project"
	SourceRuntime Source = "runtime"
)
