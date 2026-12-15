package sidebar

// ProfileForRole selects the activity surfaces relevant to an agent role.
// The development leads care about source changes and bugs; pentest leads care
// about discovered assets and findings.
func ProfileForRole(role string) Profile {

	if role == "pentest-lead" || role == "pentester" {
		return ProfilePentest
	} else {
		return ProfileDevelopment
	}

}
