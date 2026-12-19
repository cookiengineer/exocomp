package types

import "exocomp/schemas"

type C2Listener struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Transport     string           `json:"transport"`
	Bind          string           `json:"bind"`
	Port          int              `json:"port"`
	Path          string           `json:"path,omitempty"`
	Domain        string           `json:"domain,omitempty"`
	ACME          bool             `json:"acme"`
	ACMEEmail     string           `json:"acme_email,omitempty"`
	ACMEStaging   bool             `json:"acme_staging"`
	CertFile      string           `json:"cert_file,omitempty"`
	KeyFile       string           `json:"key_file,omitempty"`
	Status        string           `json:"status"`
	URL           string           `json:"url,omitempty"`
	CreatedAt     schemas.Datetime `json:"created_at"`
	CertificateAt string           `json:"certificate_at,omitempty"`
	CertificateTo string           `json:"certificate_to,omitempty"`
}
