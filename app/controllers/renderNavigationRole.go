//go:build wasm

package controllers

import app_types "exocomp-app/types"
import "strings"

import "github.com/cookiengineer/gooey/components/app"

func resolveNavigationRole(role string) string {

	selected_role := strings.TrimSpace(role)

	if selected_role == "" {
		selected_role = "software-lead"
	}

	return selected_role

}

func navigationRoleAllows(roles string, role string) bool {

	for _, candidate := range strings.Split(roles, ",") {

		if strings.TrimSpace(candidate) == role {
			return true
		}

	}

	return false

}

func renderNavigationRole(main *app.Main, config *app_types.Config) {

	role := ""

	if config != nil {
		role = config.Role
	}

	selected_role := resolveNavigationRole(role)

	if main == nil || main.Header == nil || main.Header.Component == nil || main.Header.Component.Element == nil {
		return
	}

	items := main.Header.Component.Element.QuerySelectorAll("ul li")

	for _, item := range items {

		item_roles := item.GetAttribute("data-roles")
		visible := navigationRoleAllows(item_roles, selected_role)

		if visible == true {
			item.RemoveAttribute("hidden")
		} else {
			item.SetAttribute("hidden", "")
		}

	}

}
