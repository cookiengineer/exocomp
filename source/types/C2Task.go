package types

import "exocomp/schemas"

type C2Task struct {
	ID          string           `json:"id"`
	ImplantID   string           `json:"implant_id"`
	AssetID     string           `json:"asset_id"`
	Method      string           `json:"method"`
	Arguments   map[string]any   `json:"arguments"`
	Status      string           `json:"status"`
	RequestedBy string           `json:"requested_by,omitempty"`
	Result      string           `json:"result,omitempty"`
	Error       string           `json:"error,omitempty"`
	CreatedAt   schemas.Datetime `json:"created_at"`
	StartedAt   schemas.Datetime `json:"started_at"`
	FinishedAt  schemas.Datetime `json:"finished_at"`
}
