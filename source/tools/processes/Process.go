package processes

import "exocomp/schemas"

type Process struct {
	ID         string           `json:"id"`
	Owner      string           `json:"owner"`
	Program    string           `json:"program"`
	Arguments  []string         `json:"arguments,omitempty"`
	Workdir    string           `json:"workdir,omitempty"`
	PID        int              `json:"pid,omitempty"`
	Status     string           `json:"status"`
	ExitCode   *int             `json:"exit_code,omitempty"`
	TTLSeconds int              `json:"ttl_seconds"`
	OutputPath string           `json:"output_path"`
	StartedAt  schemas.Datetime `json:"started_at"`
	FinishedAt schemas.Datetime `json:"finished_at,omitempty"`
	UpdatedAt  schemas.Datetime `json:"updated_at"`
}
