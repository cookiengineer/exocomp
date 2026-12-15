package interaction

func parameterItems(tool Tool, keys []string) []Item {

	result := make([]Item, 0, len(keys))

	for _, key := range keys {

		parameter := parameterByName(tool, key)

		result = append(result, Item{
			Kind:        "parameter",
			Value:       parameter.Name,
			Description: parameter.Description,
			Type:        parameter.Type,
			Required:    parameter.Required,
		})

	}

	if len(result) > 8 {
		result = result[0:8]
	}

	return result

}
