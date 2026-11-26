package jobs

import "exocomp/schemas"

type Job struct {
	ID         string           `json:"id"`
	Owner      string           `json:"owner"`
	Kind       string           `json:"kind"`
	Program    string           `json:"program"`
	Arguments  []string         `json:"arguments,omitempty"`
	Container  string           `json:"container,omitempty"`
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
