package layout

// Compute resolves sidebar visibility and widths from an available main axis
// size. The adapter supplies thresholds and unit ranges in its own units.
func Compute(available int, metrics Metrics, is_agent_enabled bool, is_activity_enabled bool) Model {

	model := Model{
		Class:        ClassCompact,
		AgentVisible: is_agent_enabled == true && available > metrics.AgentBreakpoint,
	}

	if model.AgentVisible == true {

		model.AgentWidth = width(available, metrics.Agent)
		model.Class = ClassStandard

	}

	if is_activity_enabled == true && available > metrics.ActivityBreakpoint {

		model.ActivityVisible = true
		model.ActivityWidth = width(available, metrics.Activity)
		model.Class = ClassWide

	}

	return model

}
