//go:build wasm

package controllers

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/components/app"
import "github.com/cookiengineer/gooey/components/interfaces"

func RegisterTo(main *app.Main, config *app_types.Config) {

	main.RegisterController("chat", app.WrapController(func(main *app.Main, view interfaces.View) *Chat {
		return NewChat(main, view, config)
	}))

	main.RegisterController("agents", app.WrapController(func(main *app.Main, view interfaces.View) *Agents {
		return NewAgents(main, view, config)
	}))

	main.RegisterController("bugs", app.WrapController(func(main *app.Main, view interfaces.View) *Bugs {
		return NewBugs(main, view, config)
	}))

	main.RegisterController("changelog", app.WrapController(func(main *app.Main, view interfaces.View) *Changelog {
		return NewChangelog(main, view, config)
	}))

	main.RegisterController("requirements", app.WrapController(func(main *app.Main, view interfaces.View) *Requirements {
		return NewRequirements(main, view, config)
	}))

	main.RegisterController("assets", app.WrapController(func(main *app.Main, view interfaces.View) *Assets {
		return NewAssets(main, view, config)
	}))

	main.RegisterController("facts", app.WrapController(func(main *app.Main, view interfaces.View) *Facts {
		return NewFacts(main, view, config)
	}))

	main.RegisterController("findings", app.WrapController(func(main *app.Main, view interfaces.View) *Findings {
		return NewFindings(main, view, config)
	}))

	main.RegisterController("samples", app.WrapController(func(main *app.Main, view interfaces.View) *Samples {
		return NewSamples(main, view, config)
	}))

}
