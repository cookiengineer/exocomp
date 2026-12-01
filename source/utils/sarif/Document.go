package sarif

type Document struct {
	Version string `json:"version"`
	Runs    []Run  `json:"runs"`
}
