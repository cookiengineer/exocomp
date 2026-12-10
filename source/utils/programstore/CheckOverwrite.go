package programstore

import "fmt"

func CheckOverwrite(playground string, name string, is_overwrite bool) error {

	programs, err0 := Read(playground)

	if err0 == nil {

		if existing := Find(programs, name); existing != nil && is_overwrite == false {
			return fmt.Errorf("programstore.CheckOverwrite: Program \"%s\" already exists.", name)
		} else {
			return nil
		}
	} else {
		return err0
	}

}
