package lint

import "go/ast"

func blockTerminates(block *ast.BlockStmt) bool {

	if block == nil || len(block.List) == 0 {
		return false
	} else {
		return statementTerminates(block.List[len(block.List)-1])
	}

}
