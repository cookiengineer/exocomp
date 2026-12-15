//go:build wasm

package components

import "strconv"

import "github.com/cookiengineer/gooey/bindings/dom"

func restoreOpenDetails(element *dom.Element, open map[string]bool) {

	if element == nil || len(open) == 0 {
		return
	}

	for _, article := range element.QuerySelectorAll("article[data-key]") {

		message_key := article.GetAttribute("data-key")

		if message_key == "" {
			continue
		}

		counts := make(map[string]int)

		for _, detail := range article.QuerySelectorAll("details.message-collapse") {

			class_name := detail.GetAttribute("class")
			index := counts[class_name]
			counts[class_name] = index + 1

			key := message_key + ":" + class_name + ":" + strconv.Itoa(index)

			if open[key] == true {
				detail.SetAttribute("open", "")
			}

		}

	}

}
