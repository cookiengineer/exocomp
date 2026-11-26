package agents

func IsCoordinatorRole(role string) bool {
	return role == "software-lead" || role == "pentest-lead"
}
