//go:build wasm

package components

import app_types "exocomp-app/types"

import "github.com/cookiengineer/gooey/bindings/dom"
import "github.com/cookiengineer/gooey/components"

func ToAssetTable(element *dom.Element) *AssetTable {

	component := components.NewComponent(element)

	return &AssetTable{
		Component: &component,
		assets:    make([]*app_types.Asset, 0),
	}

}
