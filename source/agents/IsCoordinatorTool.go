package agents

func IsCoordinatorTool(name string) bool {

	switch name {

	case "agents.Hire",
		"agents.Define",
		"agents.Remove",
		"agents.Wait",
		"agents.Answer",
		"agents.Steer",
		"agents.Trace",
		"agents.List",
		"agents.Roles",
		"agents.Fire",
		"harnesses.Define",
		"harnesses.Remove":
		return true

	default:
		return false

	}

}
