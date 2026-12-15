//go:build wasm

package controllers

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/components/app"

func renderNavigationRole(main *app.Main, config *app_types.Config) {

	role := ""

	if config != nil {
		role = config.Role
	}

	if role != "pentest-lead" {
		role = "software-lead"
	}

	if main == nil || main.Header == nil || main.Header.Component == nil || main.Header.Component.Element == nil {
		return
	}

	items := main.Header.Component.Element.QuerySelectorAll("ul li")

	for _, item := range items {

		item_role := item.GetAttribute("data-role")

		if item_role == "both" || item_role == role {
			item.RemoveAttribute("hidden")
		} else {
			item.SetAttribute("hidden", "")
		}

	}

}
