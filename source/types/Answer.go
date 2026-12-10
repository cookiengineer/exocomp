package types

// Answer is the parent-to-child JSONL payload that resolves a proxied
// contractor question or permission request.
type Answer struct {
	ID           string       `json:"id"`
	Answer       string       `json:"answer"`
	Capabilities []Capability `json:"capabilities,omitempty"`
}
