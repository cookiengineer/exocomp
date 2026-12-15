//go:build wasm

package components

import sidebar_model "exocomp/utils/chat/sidebar"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"
import "github.com/cookiengineer/gooey/components/interfaces"
import "github.com/cookiengineer/gooey/components/utils"

// ActivitySidebar renders the shared changelog and open-bug sidebar model.
type ActivitySidebar struct {
	Component *components.Component `json:"component"`
	Model     sidebar_model.Model   `json:"-"`
}

func NewActivitySidebar() ActivitySidebar {

	element := dom.GetDocument().CreateElement("aside")
	component := components.NewComponent(element)

	return ActivitySidebar{Component: &component}

}

func (sidebar *ActivitySidebar) SetModel(model sidebar_model.Model) {

	sidebar.Model = model
	sidebar.Render()

}

func (sidebar *ActivitySidebar) Disable() bool {
	return false
}

func (sidebar *ActivitySidebar) Enable() bool {
	return false
}

func (sidebar *ActivitySidebar) SetScheduler(scheduler interfaces.Scheduler) {

	if sidebar.Component != nil {
		sidebar.Component.SetScheduler(scheduler)
	}

}

func (sidebar *ActivitySidebar) Mount() bool {
	return sidebar.Component != nil && sidebar.Component.Element != nil
}

func (sidebar *ActivitySidebar) Query(query string) interfaces.Component {

	selectors := utils.SplitQuery(query)

	if len(selectors) == 1 && sidebar.Component != nil && sidebar.Component.Element != nil && utils.MatchesQuery(sidebar.Component.Element, selectors[0]) == true {
		return sidebar
	} else {
		return nil
	}

}

func (sidebar *ActivitySidebar) Render() *dom.Element {

	if sidebar.Component.Element != nil {
		sidebar.Component.Element.SetInnerHTML(renderSidebarModel("activity", sidebar.Model))
	}

	return sidebar.Component.Element

}

func (sidebar *ActivitySidebar) String() string {
	return "<aside>" + sidebar.Component.Element.InnerHTML + "</aside>"
}

func (sidebar *ActivitySidebar) Unmount() bool {
	return true
}
