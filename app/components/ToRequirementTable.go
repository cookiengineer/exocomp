//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToRequirementTable(element *dom.Element) *RequirementTable {

	component := components.NewComponent(element)

	return &RequirementTable{
		Component:    &component,
		requirements: make([]*app_types.Requirement, 0),
	}

}
