package chromium

type InterceptEntry struct {
	RuleID          string
	URL             string
	Stage           string
	Method          string
	Status          int
	RequestHeaders  map[string]string
	ResponseHeaders map[string]string
	RequestBody     string
	ResponseBody    string
	Error           string
}
