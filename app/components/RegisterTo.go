//go:build wasm

package components

import "github.com/cookiengineer/gooey/components"

func RegisterTo(document *components.Document) {

	document.Register("agent-list", components.WrapComponent(ToAgentList))
	document.Register("tool-call", components.WrapComponent(ToToolCall))
	document.Register("message-list", components.WrapComponent(ToMessageList))
	document.Register("chat-footer", components.WrapComponent(ToChatFooter))
	document.Register("chat-prompt", components.WrapComponent(ToChatPrompt))
	document.Register("agent-timeline", components.WrapComponent(ToAgentTimeline))
	document.Register("agents-sidebar", components.WrapComponent(ToAgentsSidebar))
	document.Register("bug-table", components.WrapComponent(ToBugTable))
	document.Register("bugs-sidebar", components.WrapComponent(ToBugsSidebar))
	document.Register("changelog-table", components.WrapComponent(ToChangelogTable))
	document.Register("changelog-sidebar", components.WrapComponent(ToChangelogSidebar))
	document.Register("requirement-table", components.WrapComponent(ToRequirementTable))
	document.Register("requirements-sidebar", components.WrapComponent(ToRequirementsSidebar))
	document.Register("asset-table", components.WrapComponent(ToAssetTable))
	document.Register("assets-sidebar", components.WrapComponent(ToAssetsSidebar))
	document.Register("fact-table", components.WrapComponent(ToFactTable))
	document.Register("facts-sidebar", components.WrapComponent(ToFactsSidebar))
	document.Register("finding-table", components.WrapComponent(ToFindingTable))
	document.Register("findings-sidebar", components.WrapComponent(ToFindingsSidebar))
	document.Register("sample-table", components.WrapComponent(ToSampleTable))
	document.Register("samples-sidebar", components.WrapComponent(ToSamplesSidebar))

}
