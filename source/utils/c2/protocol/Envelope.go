package protocol

type Envelope struct {
	Version   int    `json:"version"`
	PublicKey string `json:"public_key"`
	Nonce     string `json:"nonce"`
	Payload   string `json:"payload"`
}
