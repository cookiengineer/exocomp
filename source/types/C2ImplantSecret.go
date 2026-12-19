package types

type C2ImplantSecret struct {
	ImplantID  string `json:"implant_id"`
	Token      string `json:"token"`
	Transport  string `json:"transport"`
	ClientCert string `json:"client_cert,omitempty"`
	ClientKey  string `json:"client_key,omitempty"`
	CACert     string `json:"ca_cert,omitempty"`
}
