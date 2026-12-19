package main

type ImplantConfig struct {
	ImplantID       string   `json:"implant_id"`
	AssetID         string   `json:"asset_id"`
	Token           string   `json:"token"`
	ServerPublicKey string   `json:"server_public_key"`
	Transport       string   `json:"transport"`
	ServerURL       string   `json:"server_url"`
	ServerCert      string   `json:"server_cert,omitempty"`
	ClientCert      string   `json:"client_cert,omitempty"`
	ClientKey       string   `json:"client_key,omitempty"`
	CACert          string   `json:"ca_cert,omitempty"`
	SleepSeconds    int      `json:"sleep_seconds"`
	JitterPercent   int      `json:"jitter_percent"`
	KillDate        string   `json:"kill_date,omitempty"`
	Label           string   `json:"label,omitempty"`
	InstallPath     string   `json:"install_path,omitempty"`
	Features        []string `json:"features,omitempty"`
}
