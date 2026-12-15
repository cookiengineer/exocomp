//go:build wasm

package controllers

import app_types "exocomp-app/types"

func sameQuestionIDs(current []*app_types.Question, next []*app_types.Question) bool {

	if len(current) != len(next) {
		return false
	} else {

		for i := 0; i < len(current); i++ {
			if current[i].ID != next[i].ID {
				return false
			}
		}

		return true

	}
}
