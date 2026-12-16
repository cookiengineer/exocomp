//go:build wasm

package controllers

import app_types "exocomp-app/types"
import "strings"

import "github.com/cookiengineer/gooey/components/app"

func renderNavigationRole(main *app.Main, config *app_types.Config) {

	role := ""

	if config != nil {
		role = config.Role
	}

	normalized := role

	if normalized != "pentest-lead" {
		normalized = "software-lead"
	}

	if main == nil || main.Header == nil || main.Header.Component == nil || main.Header.Component.Element == nil {
		return
	}

	items := main.Header.Component.Element.QuerySelectorAll("ul li")

	for _, item := range items {

		item_role := item.GetAttribute("data-role")
		item_roles := item.GetAttribute("data-roles")
		visible := false

		if item_roles != "" {

			for _, candidate := range strings.Split(item_roles, ",") {

				if strings.TrimSpace(candidate) == role {

					visible = true
					break

				}

			}

		} else if item_role == "both" || item_role == normalized {
			visible = true
		}

		if visible == true {
			item.RemoveAttribute("hidden")
		} else {
			item.SetAttribute("hidden", "")
		}

	}

}
