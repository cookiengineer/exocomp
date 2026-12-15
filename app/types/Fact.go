package types

import app_schemas "exocomp-app/schemas"

type Fact struct {
	ID          string               `json:"id"`
	Summary     string               `json:"summary"`
	Detail      string               `json:"detail,omitempty"`
	Kind        string               `json:"kind"`
	Confidence  string               `json:"confidence"`
	Evidence    string               `json:"evidence,omitempty"`
	AssetIDs    []string             `json:"asset_ids,omitempty"`
	FindingIDs  []string             `json:"finding_ids,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Source      string               `json:"source,omitempty"`
	CreatedAt   app_schemas.Datetime `json:"created_at"`
	UpdatedAt   app_schemas.Datetime `json:"updated_at"`
	ConfirmedAt app_schemas.Datetime `json:"confirmed_at,omitempty"`
	ConfirmedBy string               `json:"confirmed_by,omitempty"`
}
