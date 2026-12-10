package lint

import "go/ast"
import "go/token"

func statementTerminates(stmt ast.Stmt) bool {

	switch typed := stmt.(type) {

	case *ast.ReturnStmt:
		return true

	case *ast.BranchStmt:
		return typed.Tok == token.BREAK || typed.Tok == token.CONTINUE || typed.Tok == token.GOTO || typed.Tok == token.FALLTHROUGH

	case *ast.ExprStmt:

		call, ok := typed.X.(*ast.CallExpr)

		if ok == true {

			ident, is_ident := call.Fun.(*ast.Ident)
			return is_ident == true && ident.Name == "panic"

		} else {

			return false

		}

	default:
		return false

	}

}
