package agents

func DeleteRole(role string) bool {

	if builtinRoles[role] == true {
		return false
	} else {

		_, ok := Roles[role]
		delete(Roles, role)
		delete(roleSources, role)

		return ok

	}

}
