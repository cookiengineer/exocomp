//go:build wasm

package controllers

type activityFinding struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Severity  string `json:"severity"`
	Endpoint  string `json:"endpoint"`
	Parameter string `json:"parameter"`
	Status    string `json:"status"`
}
