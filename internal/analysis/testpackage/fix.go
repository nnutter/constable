package testpackage

import (
	"bytes"
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func canBeBlackbox(pass *analysis.Pass, file *ast.File, tf *token.File, basePkg string) bool {
	if hasCrossFileIncomingRefs(pass, file, tf) || hasExternalReceiverMethod(pass, file, tf) {
		return false
	}
	if usesInaccessibleExternal(pass, file, tf) {
		return false
	}
	if basePkg == "main" {
		return len(collectPackageRefs(pass, file, tf)) == 0
	}
	return true
}

func blackboxFix(pass *analysis.Pass, file *ast.File, tf *token.File, basePkg string) *analysis.SuggestedFix {
	src, err := pass.ReadFile(tf.Name())
	if err != nil || isCgoFile(file) {
		return nil
	}
	refs := collectPackageRefs(pass, file, tf)
	edits := []analysis.TextEdit{{
		Pos:     file.Name.Pos(),
		End:     file.Name.End(),
		NewText: []byte(basePkg + "_test"),
	}}
	if len(refs) == 0 {
		return &analysis.SuggestedFix{
			Message:   fmt.Sprintf("use package %s_test", basePkg),
			TextEdits: edits,
		}
	}
	if !canImportBasePkg(pass, file, tf, basePkg, refs) {
		return nil
	}
	importEdits, ok := addImportEdits(file, tf, src, pass.Pkg.Path())
	if !ok {
		return nil
	}
	edits = append(edits, importEdits...)
	prefix := []byte(basePkg + ".")
	for _, id := range refs {
		edits = append(edits, analysis.TextEdit{
			Pos:     id.Pos(),
			End:     id.Pos(),
			NewText: prefix,
		})
	}
	return &analysis.SuggestedFix{
		Message:   fmt.Sprintf("use package %s_test", basePkg),
		TextEdits: edits,
	}
}

func hasCrossFileIncomingRefs(pass *analysis.Pass, file *ast.File, tf *token.File) bool {
	for _, other := range pass.Files {
		if other == file {
			continue
		}
		if fileReferencesTarget(pass, other, tf) {
			return true
		}
	}
	return false
}

func fileReferencesTarget(pass *analysis.Pass, other *ast.File, tf *token.File) bool {
	found := false
	ast.Inspect(other, func(node ast.Node) bool {
		if found {
			return false
		}
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		obj := pass.TypesInfo.Uses[id]
		if isPkgObj(pass, obj) && declaredInFile(pass.Fset, tf, obj) {
			found = true
			return false
		}
		return true
	})
	return found
}

func hasExternalReceiverMethod(pass *analysis.Pass, file *ast.File, tf *token.File) bool {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || isNilRecv(fn) {
			continue
		}
		id := receiverBaseIdent(fn.Recv.List[0].Type)
		if id == nil {
			return true
		}
		obj := pass.TypesInfo.Uses[id]
		if obj == nil || !declaredInFile(pass.Fset, tf, obj) {
			return true
		}
	}
	return false
}

func receiverBaseIdent(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return e
		default:
			return nil
		}
	}
}

func usesInaccessibleExternal(pass *analysis.Pass, file *ast.File, tf *token.File) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if found {
			return false
		}
		switch n := node.(type) {
		case *ast.Ident:
			if isInaccessibleExternalIdent(pass, tf, n) {
				found = true
				return false
			}
		case *ast.CompositeLit:
			if hasInaccessibleExternalField(pass, tf, n) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func isInaccessibleExternalIdent(pass *analysis.Pass, tf *token.File, id *ast.Ident) bool {
	obj := pass.TypesInfo.Uses[id]
	if obj == nil {
		return false
	}
	if !isSamePkg(obj, pass.Pkg) || declaredInFile(pass.Fset, tf, obj) {
		return false
	}
	return !obj.Exported() || declaredInTestFile(pass.Fset, obj)
}

func hasInaccessibleExternalField(pass *analysis.Pass, tf *token.File, lit *ast.CompositeLit) bool {
	if len(lit.Elts) == 0 {
		return false
	}
	if _, isKV := lit.Elts[0].(*ast.KeyValueExpr); isKV {
		return false
	}
	tv, ok := pass.TypesInfo.Types[lit]
	if !ok {
		return false
	}
	st := unwrapStructType(tv.Type)
	if st == nil {
		return false
	}
	for field := range st.Fields() {
		if isPkgObj(pass, field) && !declaredInFile(pass.Fset, tf, field) {
			if !field.Exported() || declaredInTestFile(pass.Fset, field) {
				return true
			}
		}
	}
	return false
}

func unwrapStructType(t types.Type) *types.Struct {
	for t != nil {
		t = types.Unalias(t)
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
			continue
		}
		st, ok := t.Underlying().(*types.Struct)
		if ok {
			return st
		}
		return nil
	}
	return nil
}

func collectPackageRefs(pass *analysis.Pass, file *ast.File, tf *token.File) []*ast.Ident {
	selectors := make(map[*ast.Ident]bool)
	var refs []*ast.Ident
	ast.Inspect(file, func(node ast.Node) bool {
		if sel, ok := node.(*ast.SelectorExpr); ok {
			selectors[sel.Sel] = true
			return true
		}
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		if isSelectorField(selectors, id) {
			return true
		}
		obj := pass.TypesInfo.Uses[id]
		if isPkgScopeRef(pass, tf, obj) {
			refs = append(refs, id)
		}
		return true
	})
	return refs
}

func isPkgScopeRef(pass *analysis.Pass, tf *token.File, obj types.Object) bool {
	return isPkgObj(pass, obj) && isPkgScope(pass, obj) && !declaredInFile(pass.Fset, tf, obj)
}

func canImportBasePkg(pass *analysis.Pass, file *ast.File, tf *token.File, basePkg string, refs []*ast.Ident) bool {
	if basePkg == "main" {
		return false
	}
	pkgPath := pass.Pkg.Path()
	if isEmpty(pkgPath) || isSyntheticPkgPath(pkgPath) {
		return false
	}
	if hasImportNameCollision(pass, file, basePkg) {
		return false
	}
	if hasFilePkgDeclNamed(pass, tf, basePkg) || usesUniverseNamed(pass, file, basePkg) {
		return false
	}
	return !hasShadowedRef(pass, file, basePkg, refs)
}

func hasImportNameCollision(pass *analysis.Pass, file *ast.File, basePkg string) bool {
	for _, spec := range file.Imports {
		pkgName := importPkgName(pass, spec)
		if pkgName == nil {
			continue
		}
		if pkgName.Name() == basePkg {
			return true
		}
		if pkgName.Name() == "." && hasExportedLookup(pkgName.Imported(), basePkg) {
			return true
		}
	}
	return false
}

func hasFilePkgDeclNamed(pass *analysis.Pass, tf *token.File, name string) bool {
	obj := pass.Pkg.Scope().Lookup(name)
	return obj != nil && declaredInFile(pass.Fset, tf, obj)
}

func usesUniverseNamed(pass *analysis.Pass, file *ast.File, name string) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if found {
			return false
		}
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		obj := pass.TypesInfo.Uses[id]
		if isUniverseNamed(obj, name) {
			found = true
			return false
		}
		return true
	})
	return found
}

func hasShadowedRef(pass *analysis.Pass, file *ast.File, basePkg string, refs []*ast.Ident) bool {
	fileScope := pass.TypesInfo.Scopes[file]
	if fileScope == nil {
		return true
	}
	for _, id := range refs {
		if isShadowedAt(pass, fileScope, basePkg, id.Pos()) {
			return true
		}
	}
	return false
}

func isShadowedAt(pass *analysis.Pass, fileScope *types.Scope, name string, pos token.Pos) bool {
	inner := fileScope.Innermost(pos)
	if inner == nil {
		return false
	}
	scope, obj := inner.LookupParent(name, pos)
	if obj == nil || isNilScope(scope) {
		return false
	}
	return scope != pass.Pkg.Scope() && isNotUniverse(scope)
}

type importSpecInfo struct {
	spec   *ast.ImportSpec
	path   string
	stdlib bool
}

func addImportEdits(file *ast.File, tf *token.File, src []byte, pkgPath string) ([]analysis.TextEdit, bool) {
	if block := importBlock(file); block != nil {
		return addToImportBlock(file, tf, src, block, pkgPath)
	}
	decls := standaloneImportDecls(file)
	if len(decls) == 1 && isUpgradeableImport(file, tf, src, decls[0]) {
		return []analysis.TextEdit{upgradeStandaloneImport(tf, src, decls[0], pkgPath)}, true
	}
	if len(decls) > 0 {
		return appendStandaloneImport(file, tf, src, decls[len(decls)-1], pkgPath)
	}
	anchor := endOfLine(src, tf.Offset(file.Name.End()))
	pos := tf.Pos(anchor)
	return []analysis.TextEdit{{
		Pos:     pos,
		End:     pos,
		NewText: []byte("\n\nimport " + strconv.Quote(pkgPath)),
	}}, true
}

func addToImportBlock(file *ast.File, tf *token.File, src []byte, block *ast.GenDecl, pkgPath string) ([]analysis.TextEdit, bool) {
	if hasCommentsIn(file, block) {
		return nil, false
	}
	specs := blockImportSpecs(block)
	quoted := strconv.Quote(pkgPath)
	if len(specs) == 0 {
		pos := tf.Pos(endOfLine(src, tf.Offset(block.Lparen)))
		return []analysis.TextEdit{{Pos: pos, End: pos, NewText: []byte("\n\t" + quoted)}}, true
	}
	indent := lineIndent(src, tf.Offset(specs[0].spec.Pos()))
	return []analysis.TextEdit{insertInBlockEdit(tf, src, specs, indent, pkgPath, quoted)}, true
}

func insertInBlockEdit(tf *token.File, src []byte, specs []importSpecInfo, indent, pkgPath, quoted string) analysis.TextEdit {
	stdlib := isStdlibPath(pkgPath)
	group := filterImportGroup(specs, stdlib)
	if len(group) == 0 {
		if stdlib {
			pos := tf.Pos(lineStart(src, tf.Offset(specs[0].spec.Pos())))
			return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte(indent + quoted + "\n\n")}
		}
		last := specs[len(specs)-1].spec
		pos := tf.Pos(endOfLine(src, tf.Offset(last.End())))
		return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte("\n\n" + indent + quoted)}
	}
	if prev, ok := importPredecessor(group, pkgPath); ok {
		pos := tf.Pos(endOfLine(src, tf.Offset(prev.spec.End())))
		return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte("\n" + indent + quoted)}
	}
	pos := tf.Pos(lineStart(src, tf.Offset(group[0].spec.Pos())))
	return analysis.TextEdit{Pos: pos, End: pos, NewText: []byte(indent + quoted + "\n")}
}

func upgradeStandaloneImport(tf *token.File, src []byte, gen *ast.GenDecl, pkgPath string) analysis.TextEdit {
	existingSpec, ok := gen.Specs[0].(*ast.ImportSpec)
	if !ok {
		return analysis.TextEdit{}
	}
	existingPath := importPath(existingSpec)
	existingText := string(src[tf.Offset(existingSpec.Pos()):tf.Offset(existingSpec.End())])
	newText := strconv.Quote(pkgPath)
	first, second := orderImportTexts(existingPath, existingText, pkgPath, newText)
	sep := "\n\t"
	if isStdlibPath(existingPath) != isStdlibPath(pkgPath) {
		sep = "\n\n\t"
	}
	return analysis.TextEdit{
		Pos:     gen.Pos(),
		End:     gen.End(),
		NewText: []byte("import (\n\t" + first + sep + second + "\n)"),
	}
}

func orderImportTexts(pathA, textA, pathB, textB string) (string, string) {
	if isStdlibPath(pathA) != isStdlibPath(pathB) {
		if isStdlibPath(pathA) {
			return textA, textB
		}
		return textB, textA
	}
	if cmp.Compare(pathA, pathB) <= 0 {
		return textA, textB
	}
	return textB, textA
}

func appendStandaloneImport(file *ast.File, tf *token.File, src []byte, last *ast.GenDecl, pkgPath string) ([]analysis.TextEdit, bool) {
	if hasCommentsIn(file, last) {
		return nil, false
	}
	end := tf.Offset(last.End())
	lineEnd := endOfLine(src, end)
	if !safeLineSuffix(src[end:lineEnd]) {
		return nil, false
	}
	pos := tf.Pos(lineEnd)
	return []analysis.TextEdit{{
		Pos:     pos,
		End:     pos,
		NewText: []byte("\nimport " + strconv.Quote(pkgPath)),
	}}, true
}

func isUpgradeableImport(file *ast.File, tf *token.File, src []byte, gen *ast.GenDecl) bool {
	if len(gen.Specs) != 1 || hasDeclDoc(gen) || hasCommentsIn(file, gen) {
		return false
	}
	if _, ok := gen.Specs[0].(*ast.ImportSpec); !ok {
		return false
	}
	end := tf.Offset(gen.End())
	return safeLineSuffix(src[end:endOfLine(src, end)])
}

func blockImportSpecs(block *ast.GenDecl) []importSpecInfo {
	specs := make([]importSpecInfo, 0, len(block.Specs))
	for _, s := range block.Specs {
		spec, ok := s.(*ast.ImportSpec)
		if !ok {
			continue
		}
		path := importPath(spec)
		specs = append(specs, importSpecInfo{spec: spec, path: path, stdlib: isStdlibPath(path)})
	}
	return specs
}

func filterImportGroup(specs []importSpecInfo, stdlib bool) []importSpecInfo {
	var group []importSpecInfo
	for _, spec := range specs {
		if spec.stdlib == stdlib {
			group = append(group, spec)
		}
	}
	return group
}

func importPredecessor(group []importSpecInfo, pkgPath string) (importSpecInfo, bool) {
	var best importSpecInfo
	found := false
	for _, item := range group {
		if item.path >= pkgPath {
			continue
		}
		if !found || isAfterPath(item.path, best.path) {
			best = item
			found = true
		}
	}
	return best, found
}

func importBlock(file *ast.File) *ast.GenDecl {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && isImportBlock(gen) {
			return gen
		}
	}
	return nil
}

func standaloneImportDecls(file *ast.File) []*ast.GenDecl {
	var decls []*ast.GenDecl
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && isStandaloneImport(gen) {
			decls = append(decls, gen)
		}
	}
	return decls
}

func importPkgName(pass *analysis.Pass, spec *ast.ImportSpec) *types.PkgName {
	if spec.Name != nil {
		if pkgName, ok := pass.TypesInfo.Defs[spec.Name].(*types.PkgName); ok {
			return pkgName
		}
		return nil
	}
	if pkgName, ok := pass.TypesInfo.Implicits[spec].(*types.PkgName); ok {
		return pkgName
	}
	return nil
}

func importPath(spec *ast.ImportSpec) string {
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return spec.Path.Value
	}
	return path
}

func isStdlibPath(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func isCgoFile(file *ast.File) bool {
	return slices.ContainsFunc(file.Imports, isCgoImport)
}

func isCgoImport(spec *ast.ImportSpec) bool {
	return importPath(spec) == "C"
}

func hasCommentsIn(file *ast.File, node ast.Node) bool {
	for _, comment := range file.Comments {
		if comment.Pos() >= node.Pos() && withinNode(comment.End(), node) {
			return true
		}
	}
	return false
}

func declaredInFile(fset *token.FileSet, tf *token.File, obj types.Object) bool {
	if obj == nil {
		return false
	}
	pos := obj.Pos()
	if !pos.IsValid() {
		return false
	}
	return fset.File(pos) == tf
}

func declaredInTestFile(fset *token.FileSet, obj types.Object) bool {
	if obj == nil {
		return false
	}
	pos := obj.Pos()
	if !pos.IsValid() {
		return false
	}
	tf := fset.File(pos)
	if tf == nil {
		return false
	}
	return strings.HasSuffix(tf.Name(), "_test.go")
}

func endOfLine(src []byte, start int) int {
	if n := bytes.IndexByte(src[start:], '\n'); n >= 0 {
		return start + n
	}
	return len(src)
}

func lineStart(src []byte, offset int) int {
	return bytes.LastIndexByte(src[:offset], '\n') + 1
}

func lineIndent(src []byte, offset int) string {
	return string(src[lineStart(src, offset):offset])
}

func safeLineSuffix(suffix []byte) bool {
	rest := strings.TrimSpace(string(suffix))
	return rest == "" || strings.HasPrefix(rest, "//")
}

func isPkgObj(pass *analysis.Pass, obj types.Object) bool {
	return obj != nil && isSamePkg(obj, pass.Pkg)
}

func isSamePkg(obj types.Object, pkg *types.Package) bool {
	return obj.Pkg() == pkg
}

func isPkgScope(pass *analysis.Pass, obj types.Object) bool {
	return obj != nil && isSameScope(obj.Parent(), pass.Pkg.Scope())
}

func isSameScope(a, b *types.Scope) bool {
	return a == b
}

func isNilRecv(fn *ast.FuncDecl) bool {
	return fn.Recv == nil || isEmptyFields(fn.Recv)
}

func isEmptyFields(fl *ast.FieldList) bool {
	return len(fl.List) == 0
}

func isDeclDocPresent(gen *ast.GenDecl) bool {
	return gen.Doc != nil
}

func hasDeclDoc(gen *ast.GenDecl) bool {
	return isDeclDocPresent(gen)
}

func isSyntheticPkgPath(path string) bool {
	return path == "command-line-arguments"
}

func hasExportedLookup(pkg *types.Package, name string) bool {
	if pkg == nil {
		return false
	}
	obj := pkg.Scope().Lookup(name)
	return obj != nil && obj.Exported()
}

func isUniverseNamed(obj types.Object, name string) bool {
	if obj == nil {
		return false
	}
	return obj.Parent() == types.Universe && matchesName(obj, name)
}

func matchesName(obj types.Object, name string) bool {
	return obj.Name() == name
}

func isNilScope(scope *types.Scope) bool {
	return scope == nil
}

func isNotUniverse(scope *types.Scope) bool {
	return scope != types.Universe
}

func isImportBlock(gen *ast.GenDecl) bool {
	return gen.Tok == token.IMPORT && gen.Lparen.IsValid()
}

func isStandaloneImport(gen *ast.GenDecl) bool {
	return gen.Tok == token.IMPORT && !gen.Lparen.IsValid()
}

func withinNode(end token.Pos, node ast.Node) bool {
	return end <= node.End()
}

func isSelectorField(selectors map[*ast.Ident]bool, id *ast.Ident) bool {
	return selectors[id]
}

func isAfterPath(a, b string) bool {
	return a > b
}
