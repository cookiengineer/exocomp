package lint

import "go/ast"
import "go/token"

func isErrorCondition(expr ast.Expr) bool {

	binary, ok := unwrapParens(expr).(*ast.BinaryExpr)

	if ok == false || binary.Op != token.NEQ {

		return false

	} else {

		left, left_ok := unwrapParens(binary.X).(*ast.Ident)
		right, right_ok := unwrapParens(binary.Y).(*ast.Ident)

		if left_ok == true && right_ok == true {

			if right.Name == "nil" {
				return isErrorName(left.Name)
			} else if left.Name == "nil" {
				return isErrorName(right.Name)
			} else {
				return false
			}

		} else {

			return false

		}

	}

}
