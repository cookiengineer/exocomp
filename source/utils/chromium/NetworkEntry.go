package chromium

type NetworkEntry struct {
	RequestID string `json:"request_id"`
	Method    string `json:"method"`
	URL       string `json:"url"`
	Status    int    `json:"status,omitempty"`
	MimeType  string `json:"mime_type,omitempty"`
	Type      string `json:"type,omitempty"`
}
