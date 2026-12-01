package assets

type fingerprintxImportLine struct {
	IP        string `json:"ip"`
	Port      int    `json:"port"`
	Service   string `json:"service"`
	Transport string `json:"transport"`
	Metadata  struct {
		Version         string              `json:"version"`
		Status          string              `json:"status"`
		StatusCode      int                 `json:"statusCode"`
		ResponseHeaders map[string][]string `json:"responseHeaders"`
	} `json:"metadata"`
}
