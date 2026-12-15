//go:build wasm

package controllers

import utils_fmt "exocomp-app/utils/fmt"
import "strings"

type detailRecord struct {
	items [][2]string
}

func (record *detailRecord) Add(label string, value string) {

	if strings.TrimSpace(value) != "" {
		record.items = append(record.items, [2]string{label, value})
	}

}

func (record *detailRecord) HTML() string {

	html := "<dl class=\"detail-list\">"

	for _, item := range record.items {

		html += "<dt>" + utils_fmt.SanitizeContent(item[0]) + "</dt>"
		html += "<dd>" + utils_fmt.SanitizeContent(item[1]) + "</dd>"

	}

	html += "</dl>"

	return html

}
