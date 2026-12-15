package types

import app_schemas "exocomp-app/schemas"

type FindingSummary struct {
	ID            string               `json:"id"`
	Title         string               `json:"title"`
	Severity      string               `json:"severity"`
	CVSS          float64              `json:"cvss"`
	CWE           string               `json:"cwe,omitempty"`
	VulnClass     string               `json:"vuln_class,omitempty"`
	Status        string               `json:"status"`
	Confidence    string               `json:"confidence"`
	ProofBasis    string               `json:"proof_basis"`
	AssetIDs      []string             `json:"asset_ids"`
	Endpoint      string               `json:"endpoint"`
	Parameter     string               `json:"parameter"`
	EvidenceCount int                  `json:"evidence_count"`
	CreatedAt     app_schemas.Datetime `json:"created_at"`
	UpdatedAt     app_schemas.Datetime `json:"updated_at"`
}
