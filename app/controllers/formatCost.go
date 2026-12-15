//go:build wasm

package controllers

import "strconv"
import "strings"

func formatCost(cost float64) string {

	value := strconv.FormatFloat(cost, 'f', 4, 64)

	if strings.Contains(value, ".") == true {

		value = strings.TrimRight(value, "0")
		value = strings.TrimRight(value, ".")

	}

	return value

}
