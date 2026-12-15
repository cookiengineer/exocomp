//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToFindingTable(element *dom.Element) *FindingTable {

	component := components.NewComponent(element)

	return &FindingTable{
		Component: &component,
		findings:  make([]*app_types.FindingSummary, 0),
	}

}
