package programstore

import "exocomp/schemas"
import "fmt"
import "os"
import "path/filepath"

func Install(playground string, name string, source_rel string, source_hash string, binary []byte, is_overwrite bool) (Program, error) {

	binary_hash := BytesSHA256(binary)
	cache_dir, err0 := BinaryDir(playground)

	if err0 == nil {

		if err1 := os.MkdirAll(cache_dir, 0755); err1 == nil {

			binary_path := filepath.Join(cache_dir, name+"-"+binary_hash[0:16])

			if err2 := os.WriteFile(binary_path, binary, 0755); err2 == nil {

				now := schemas.NewDatetime()
				entry := Program{
					Name:         name,
					Source:       filepath.ToSlash(source_rel),
					SourceSHA256: source_hash,
					BinaryPath:   binary_path,
					BinarySHA256: binary_hash,
					CreatedAt:    now,
					UpdatedAt:    now,
				}

				if err3 := Store(playground, entry, is_overwrite); err3 == nil {

					return entry, nil
				} else {

					os.Remove(binary_path)
					return Program{}, err3

				}

			} else {
				return Program{}, fmt.Errorf("programstore.Install: Cannot write the program binary.")
			}

		} else {
			return Program{}, fmt.Errorf("programstore.Install: Cannot create the program cache.")
		}
	} else {
		return Program{}, fmt.Errorf("programstore.Install: Cannot resolve the program cache.")
	}

}
