//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToAgentList(element *dom.Element) *AgentList {

	var self AgentList

	component := components.NewComponent(element)

	self.Component = &component
	self.Agents = make(map[string]*app_types.Agent)

	return &self

}
