package chromium

type InterceptRule struct {
	ID            string
	URLPattern    string
	Stage         string
	ResourceType  string
	SetHeaders    map[string]string
	RemoveHeaders []string
	Method        string
	Body          string
	RewriteURL    string
	Status        int
	ResponseBody  string
}
