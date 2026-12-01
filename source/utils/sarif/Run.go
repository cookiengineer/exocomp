package sarif

type Run struct {
	Tool    Tool     `json:"tool"`
	Results []Result `json:"results"`
}
