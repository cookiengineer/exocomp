package html

import utils_text "exocomp/utils/text"
import "exocomp-app/schemas"
import std_html "html"
import "strings"

func RenderMessage(message *schemas.Message, with_empty_content bool) string {

	if message == nil {
		return ""
	} else {

		if message.Role == "assistant" {

			html := ""

			if message.ReasoningContent != "" {
				html += renderCollapse("reasoning", "Thought", previewText(message.ReasoningContent), RenderMarkdown(message.ReasoningContent))
			}

			if message.Content != "" {
				html += RenderMarkdown(message.Content)
			}

			for _, tool_call := range message.ToolCalls {
				html += renderToolCall(tool_call)
			}

			if html != "" {
				return html
			} else if with_empty_content == true {
				return "(no content)"
			}

		} else if message.Role == "system" {

			if message.Content != "" {
				return renderCollapse("system", "System", previewText(message.Content), RenderMarkdown(message.Content))
			} else if with_empty_content == true {
				return "(no content)"
			}

		} else if message.Role == "tool" {

			label := "Tool"

			if strings.TrimSpace(message.ToolName) != "" {
				label = "Tool · " + strings.TrimSpace(message.ToolName)
			}

			if message.Content != "" {
				return renderCollapse("tool-output", label, previewText(message.Content), "<pre>"+std_html.EscapeString(utils_text.SanitizeText(message.Content))+"</pre>")
			} else {

				return renderCollapse("tool-output", label, "(no content)", "<pre>(no content)</pre>")

			}

		} else if message.Role == "user" {

			if message.Content != "" {
				return RenderMarkdown(message.Content)
			} else if with_empty_content == true {
				return "(no content)"
			}

		}

		return ""

	}
}
