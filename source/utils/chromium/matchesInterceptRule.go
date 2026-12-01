package chromium

func matchesInterceptRule(rule InterceptRule, url string, stage string, resource_type string) bool {

	if rule.Stage != "" && rule.Stage != stage {
		return false
	} else if rule.ResourceType != "" && rule.ResourceType != resource_type {
		return false
	}

	pattern := rule.URLPattern

	if pattern == "" {
		pattern = "*"
	}

	return wildcardMatch(pattern, url)

}
