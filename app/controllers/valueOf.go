//go:build wasm

package controllers

import "strings"

import "github.com/cookiengineer/gooey/bindings/dom"

func valueOf(root *dom.Element, query string) string {

	element := root.QuerySelector(query)

	if element == nil || element.Value == nil {
		return ""
	} else {

		return strings.TrimSpace(element.Value.Get("value").String())

	}

}
