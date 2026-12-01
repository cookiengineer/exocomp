package programstore

func Map(programs []Program) map[string]string {

	result := make(map[string]string, len(programs))

	for _, program := range programs {
		result[program.Name] = program.BinaryPath
	}

	return result

}
