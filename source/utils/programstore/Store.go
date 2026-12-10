package programstore

import utils_fs "exocomp/utils/fs"
import "fmt"

func Store(playground string, entry Program, is_overwrite bool) error {

	return utils_fs.WithLock(definedProgramsLockPath(playground), func() error {

		programs, err0 := Read(playground)

		if err0 == nil {

			if existing := Find(programs, entry.Name); existing != nil {

				if is_overwrite == false {
					return fmt.Errorf("programstore.Store: Program \"%s\" already exists.", entry.Name)
				} else {

					entry.CreatedAt = existing.CreatedAt

					for index := range programs {

						if programs[index].Name == entry.Name {

							programs[index] = entry
							break

						}

					}

					return Write(playground, programs)

				}

			} else {

				programs = append(programs, entry)
				return Write(playground, programs)

			}

		} else {
			return err0
		}

	})

}
