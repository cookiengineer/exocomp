package components

import "exocomp/utils/chat/commands"
import "exocomp/utils/chat/interaction"

func toolsFromCatalog(catalog *commands.Catalog) []interaction.Tool {

	if catalog != nil {
		return toolsFromSchemas(catalog.Tools())
	} else {
		return []interaction.Tool{}
	}

}
