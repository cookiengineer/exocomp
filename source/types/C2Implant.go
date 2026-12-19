package types

import "exocomp/schemas"

type C2Implant struct {
	ID          string           `json:"id"`
	AssetID     string           `json:"asset_id"`
	Name        string           `json:"name"`
	Transport   string           `json:"transport"`
	Status      string           `json:"status"`
	Hostname    string           `json:"hostname,omitempty"`
	OS          string           `json:"os,omitempty"`
	Arch        string           `json:"arch,omitempty"`
	User        string           `json:"user,omitempty"`
	InstallPath string           `json:"install_path,omitempty"`
	Label       string           `json:"label,omitempty"`
	LastTaskID  string           `json:"last_task_id,omitempty"`
	FirstSeen   schemas.Datetime `json:"first_seen"`
	LastSeen    schemas.Datetime `json:"last_seen"`
	CreatedAt   schemas.Datetime `json:"created_at"`
}
