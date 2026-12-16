package compaction

import "strings"

func truncateContent(content string, max_chars int) string {

	if max_chars <= 0 || len(content) <= max_chars {
		return content
	} else {
		return strings.TrimSpace(content[:max_chars]) + "\n[truncated]"
	}

}
