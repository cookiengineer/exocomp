package chromium

import "encoding/json"

type Cookie struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Secure   bool    `json:"secure"`
	HTTPOnly bool    `json:"httpOnly"`
	Expires  float64 `json:"expires,omitempty"`
}

type cookieResult struct {
	Cookies []Cookie `json:"cookies"`
}

type jsonValue struct {
	Type        string          `json:"type"`
	Value       json.RawMessage `json:"value"`
	Description string          `json:"description"`
}

type evaluateResult struct {
	Result           jsonValue `json:"result"`
	ExceptionDetails *struct {
		Text string `json:"text"`
	} `json:"exceptionDetails,omitempty"`
}

type scopedResult struct {
	Result json.RawMessage `json:"result"`
}

type screenshotResult struct {
	Data string `json:"data"`
}
