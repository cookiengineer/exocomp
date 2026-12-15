package fmt

import utils_text "exocomp/utils/text"
import "strings"

var sanitizeReplacer = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	"\"", "&quot;",
	"'", "&#39;",
)

func SanitizeContent(raw string) string {
	return sanitizeReplacer.Replace(utils_text.SanitizeText(raw))
}
