package sidebar

// BuildActivity creates the development activity model used by default.
func BuildActivity(title string, entries []ActivityEntry) Model {

	return BuildProfile(title, ProfileDevelopment, entries)

}
