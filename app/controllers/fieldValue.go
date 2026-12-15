//go:build wasm

package controllers

import "strings"

import "github.com/cookiengineer/gooey/components/content"

func fieldValue(fieldset *content.Fieldset, name string) string {

	value := fieldset.ValueOf(name)

	if value.IsUndefined() || value.IsNull() {
		return ""
	} else {

		return strings.TrimSpace(value.String())

	}

}
