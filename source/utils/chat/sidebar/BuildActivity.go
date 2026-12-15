package sidebar

// BuildActivity creates the development activity model used by default.
func BuildActivity(entries []ActivityEntry) Model {

	return BuildProfile(ProfileDevelopment, entries)

}
