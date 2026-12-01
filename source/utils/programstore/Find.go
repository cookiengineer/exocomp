package programstore

func Find(programs []Program, name string) *Program {

	for index := range programs {

		if programs[index].Name == name {
			return &programs[index]
		}

	}

	return nil

}
