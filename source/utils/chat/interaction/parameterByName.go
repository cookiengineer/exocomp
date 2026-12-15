package interaction

func parameterByName(tool Tool, name string) Parameter {

	for _, parameter := range tool.Parameters {
		if parameter.Name == name {
			return parameter
		}
	}

	return Parameter{Name: name}

}
