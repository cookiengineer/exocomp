//go:build wasm

package components

import "strconv"

import "github.com/cookiengineer/gooey/bindings/dom"

func snapshotOpenDetails(element *dom.Element) map[string]bool {

	result := make(map[string]bool)

	if element == nil {
		return result
	} else {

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

				if detail.HasAttribute("open") == true {

					key := message_key + ":" + class_name + ":" + strconv.Itoa(index)
					result[key] = true

				}

			}

		}

		return result

	}

}
