package chromium

type fetchRequestPaused struct {
	RequestID           string             `json:"requestId"`
	Request             fetchPausedRequest `json:"request"`
	ResourceType        string             `json:"resourceType"`
	ResponseErrorReason string             `json:"responseErrorReason"`
	ResponseStatusCode  int                `json:"responseStatusCode"`
	ResponseStatusText  string             `json:"responseStatusText"`
	ResponseHeaders     []fetchHeaderEntry `json:"responseHeaders"`
}
