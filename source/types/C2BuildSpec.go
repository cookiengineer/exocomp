package types

type C2BuildSpec struct {
	ImplantID       string `json:"implant_id"`
	AssetID         string `json:"asset_id"`
	Token           string `json:"token"`
	ServerPublicKey string `json:"server_public_key"`
	Transport       string `json:"transport"`
	ServerCert      string `json:"server_cert,omitempty"`
	ClientCert      string `json:"client_cert,omitempty"`
	ClientKey       string `json:"client_key,omitempty"`
	CACert          string `json:"ca_cert,omitempty"`
}
