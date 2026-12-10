package lint

import "go/ast"

func checkErrorFirst(_ *Context, file *File) []Diagnostic {

	if file.IsTest == true {
		return nil
	} else {

		result := make([]Diagnostic, 0)

		for _, list := range collectStatementLists(file) {

			for index, stmt := range list.Stmts {

				if_stmt, ok := stmt.(*ast.IfStmt)

				if ok == false || isErrorCondition(if_stmt.Cond) == false || blockTerminates(if_stmt.Body) == false {
					continue
				}

				if if_stmt.Else != nil {
					result = append(
						result,
						file.Diagnostic(
							"branch/error-first",
							if_stmt.Pos(),
							"error branch is checked first; put the success path in the if and the error path in else",
						),
					)
				} else if index < len(list.Stmts)-1 && list.Depth >= 3 {
					result = append(
						result,
						file.Diagnostic(
							"branch/error-first",
							if_stmt.Pos(),
							"nested guard returns on err != nil; put the success path first",
						),
					)
				}

			}

		}

		return result

	}

}
