//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToAgentTimeline(element *dom.Element) *AgentTimeline {

	component := components.NewComponent(element)

	return &AgentTimeline{
		Component: &component,
		agents:    make([]*app_types.Agent, 0),
		zoom:      1.0,
	}

}
