package complexity

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// suppressedFuncs returns the function declarations that carry a
// //nolint:complexity comment, keyed by declaration. The comment map attaches
// a comment to the largest node it belongs to, NilAway's rule, so a comment
// above a function suppresses it, and a comment inside it suppresses it too.
func suppressedFuncs(pass *analysis.Pass) map[*ast.FuncDecl]bool {
	suppressed := make(map[*ast.FuncDecl]bool)
	for _, file := range pass.Files {
		collectSuppressed(pass, file, suppressed)
	}
	return suppressed
}

func collectSuppressed(pass *analysis.Pass, file *ast.File, suppressed map[*ast.FuncDecl]bool) {
	parents := parentMap(file)
	commentMap := ast.NewCommentMap(pass.Fset, file, file.Comments)
	for node, groups := range commentMap {
		if !commentMapHasNoLint(groups) {
			continue
		}
		if decl := outerFuncDecl(parents, node); decl != nil {
			suppressed[decl] = true
		}
	}
}

// parentMap maps every node in file to the node that directly contains it.
func parentMap(file *ast.File) map[ast.Node]ast.Node {
	parents := make(map[ast.Node]ast.Node)
	var stack []ast.Node
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[node] = stack[len(stack)-1]
		}
		stack = append(stack, node)
		return true
	})
	return parents
}

// outerFuncDecl returns the innermost function declaration that contains node,
// or nil when node sits outside every function. A function literal adds its
// branches to the function that holds it, so the walk passes through it.
func outerFuncDecl(parents map[ast.Node]ast.Node, node ast.Node) *ast.FuncDecl {
	for node != nil {
		if decl, ok := node.(*ast.FuncDecl); ok {
			return decl
		}
		node = parents[node]
	}
	return nil
}

func commentMapHasNoLint(groups []*ast.CommentGroup) bool {
	for _, group := range groups {
		for _, comment := range group.List {
			if nolintComplexity(comment.Text) {
				return true
			}
		}
	}
	return false
}

// nolintComplexity reports whether a comment suppresses the complexity
// analyzer. The parser mirrors NilAway's: a bare //nolint does not name this
// analyzer, and an explanation after // is ignored.
func nolintComplexity(text string) bool {
	text = strings.TrimLeft(text, "/ ")
	if !strings.HasPrefix(text, "nolint") {
		return false
	}
	split := strings.Split(text, "//")
	text = strings.TrimSpace(split[0])
	parts := strings.Split(text, ":")
	if len(parts) == 1 {
		return false
	}
	for linter := range strings.SplitSeq(strings.TrimSpace(parts[1]), ",") {
		if strings.EqualFold(strings.TrimSpace(linter), "complexity") {
			return true
		}
	}
	return false
}
