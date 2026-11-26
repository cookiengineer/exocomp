package chromium

type cdpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
