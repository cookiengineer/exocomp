package blueprints

import "exocomp/types"

// HarnessEntry is one harness definition with its provenance.
type HarnessEntry struct {
	Harness *types.Harness
	Source  Source
	Builtin bool
}
