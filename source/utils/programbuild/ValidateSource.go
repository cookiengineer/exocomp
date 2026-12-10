package programbuild

import "fmt"
import "go/ast"
import "go/parser"
import "go/token"
import "strconv"
import "strings"

func ValidateSource(path string) (bool, error) {

	file, err0 := parser.ParseFile(token.NewFileSet(), path, nil, 0)

	if err0 == nil {

		if file.Name == nil || file.Name.Name != "main" {
			return false, fmt.Errorf("programbuild.ValidateSource: Source must declare package main.")
		} else {

			has_main := false

			for _, declaration := range file.Decls {

				if function, ok := declaration.(*ast.FuncDecl); ok == true {

					if function.Recv == nil && function.Name != nil && function.Name.Name == "main" {

						has_main = true
						break

					}

				}

			}

			if has_main == false {
				return false, fmt.Errorf("programbuild.ValidateSource: Source must declare func main.")
			} else {

				has_external := false

				for _, import_spec := range file.Imports {

					import_path, err1 := strconv.Unquote(import_spec.Path.Value)

					if err1 == nil {

						if import_path == "C" {
							return false, fmt.Errorf("programbuild.ValidateSource: CGO imports are not allowed.")
						} else if strings.HasPrefix(import_path, ".") == true || strings.HasPrefix(import_path, "/") == true {
							return false, fmt.Errorf("programbuild.ValidateSource: Relative imports are not allowed.")
						} else {

							first := strings.Split(import_path, "/")[0]

							if strings.Contains(first, ".") == false {
								// Standard library import.
							} else if strings.HasPrefix(import_path, "golang.org/x/") == true {
								has_external = true
							} else {
								return false, fmt.Errorf("programbuild.ValidateSource: Import \"%s\" is not allowed. Only the standard library and golang.org/x are allowed.", import_path)
							}

						}
					} else {
						return false, fmt.Errorf("programbuild.ValidateSource: Invalid import path.")
					}

				}

				return has_external, nil

			}

		}
	} else {
		return false, fmt.Errorf("programbuild.ValidateSource: Cannot parse Go source.")
	}

}
