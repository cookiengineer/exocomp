package types

import "exocomp/schemas"

type C2PersistenceEntry struct {
	ID        string           `json:"id"`
	ImplantID string           `json:"implant_id"`
	AssetID   string           `json:"asset_id"`
	Backend   string           `json:"backend"`
	Name      string           `json:"name"`
	Path      string           `json:"path,omitempty"`
	Content   string           `json:"content,omitempty"`
	CreatedAt schemas.Datetime `json:"created_at"`
}
