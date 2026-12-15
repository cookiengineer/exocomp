package html

import utils_text "exocomp/utils/text"
import "exocomp-app/schemas"
import std_html "html"
import "strings"

func renderToolCall(tool_call schemas.ToolCall) string {

	name := strings.TrimSpace(tool_call.Function.Name)

	if name == "" {
		name = "Tool"
	}

	return renderCollapse(
		"tool-call",
		"Tool · "+name,
		toolCallPreview(tool_call),
		"<pre>"+std_html.EscapeString(utils_text.SanitizeText(toolCallContent(tool_call)))+"</pre>",
	)

}
