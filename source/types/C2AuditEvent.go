package types

import "exocomp/schemas"

type C2AuditEvent struct {
	ID        string           `json:"id"`
	Time      schemas.Datetime `json:"time"`
	Agent     string           `json:"agent,omitempty"`
	AssetID   string           `json:"asset_id,omitempty"`
	ImplantID string           `json:"implant_id,omitempty"`
	Method    string           `json:"method"`
	Outcome   string           `json:"outcome"`
	Detail    string           `json:"detail,omitempty"`
}
