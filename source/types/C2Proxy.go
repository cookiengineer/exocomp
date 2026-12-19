package types

import "exocomp/schemas"

type C2Proxy struct {
	ID        string           `json:"id"`
	ImplantID string           `json:"implant_id"`
	AssetID   string           `json:"asset_id"`
	Agent     string           `json:"agent,omitempty"`
	LocalAddr string           `json:"local_addr"`
	Status    string           `json:"status"`
	CreatedAt schemas.Datetime `json:"created_at"`
	ExpiresAt schemas.Datetime `json:"expires_at"`
}
