//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToSampleTable(element *dom.Element) *SampleTable {

	component := components.NewComponent(element)

	return &SampleTable{
		Component: &component,
		samples:   make([]*app_types.SampleSummary, 0),
	}

}
