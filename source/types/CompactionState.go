package types

import "exocomp/schemas"

type CompactionState struct {
	Summary         string           `json:"summary,omitempty" yaml:"summary,omitempty"`
	SummarizedCount int              `json:"summarized-count" yaml:"summarized-count"`
	Compactions     int              `json:"compactions" yaml:"compactions"`
	UpdatedAt       schemas.Datetime `json:"updated-at,omitempty" yaml:"updated-at,omitempty"`
}
