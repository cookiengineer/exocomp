package programstore

import "exocomp/schemas"

type Program struct {
	Name         string           `json:"name"`
	Source       string           `json:"source"`
	SourceSHA256 string           `json:"source_sha256"`
	BinaryPath   string           `json:"binary_path"`
	BinarySHA256 string           `json:"binary_sha256"`
	Owner        string           `json:"owner"`
	CreatedAt    schemas.Datetime `json:"created_at"`
	UpdatedAt    schemas.Datetime `json:"updated_at"`
}
