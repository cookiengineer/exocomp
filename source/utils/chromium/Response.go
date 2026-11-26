package chromium

import "net/http"

type Response struct {
	Status  int
	Headers http.Header
	Body    string
	URL     string
}
