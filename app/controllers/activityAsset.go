//go:build wasm

package controllers

type activityAsset struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	URL      string `json:"url"`
	Endpoint string `json:"endpoint"`
	Tested   bool   `json:"tested"`
}
