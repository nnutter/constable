package report

import "fmt"

func MutatesPointerParameter(name string) string {
	return fmt.Sprintf("//constable:nonmutating function mutates pointer parameter %s", name)
}

func MutatesReceiver(name string) string {
	return fmt.Sprintf("//constable:nonmutating method mutates receiver %s", name)
}

func MutatesParameter(name string) string {
	return fmt.Sprintf("//constable:nonmutating function mutates parameter %s", name)
}

func DeletesFromMapParameter(name string) string {
	return fmt.Sprintf("//constable:nonmutating function deletes from map parameter %s", name)
}

func MethodShouldBeInSameFile(typeName, methodName string) string {
	return fmt.Sprintf("method %s of type %s should be in same file as type definition", methodName, typeName)
}

func MethodShouldBeSorted(typeName, methodName, otherMethod string) string {
	return fmt.Sprintf("method %s of type %s should be sorted before method %s", methodName, typeName, otherMethod)
}

func MethodShouldBeGrouped(typeName, methodName, otherMethod string) string {
	return fmt.Sprintf("method %s of type %s should be grouped with method %s", methodName, typeName, otherMethod)
}

func UseTestifyInstead(testingMethod, testifyPackage string) string {
	return fmt.Sprintf("use testify/%s instead of testing.%s", testifyPackage, testingMethod)
}

func ComplexityExceedsLimit(name string, complexity, limit int) string {
	return fmt.Sprintf("cyclomatic complexity %d exceeds limit %d (function %s)", complexity, limit, name)
}

func UsePredicateInstead(expr string) string {
	return fmt.Sprintf("use predicate function instead of %q in compound conditional", expr)
}

func PureMutatesPointerParameter(name string) string {
	return fmt.Sprintf("//constable:pure function mutates pointer parameter %s", name)
}

func PureMutatesReceiver(name string) string {
	return fmt.Sprintf("//constable:pure method mutates receiver %s", name)
}

func PureMutatesParameter(name string) string {
	return fmt.Sprintf("//constable:pure function mutates parameter %s", name)
}

func PureDeletesFromMapParameter(name string) string {
	return fmt.Sprintf("//constable:pure function deletes from map parameter %s", name)
}

func PureSpawnsGoroutine() string {
	return "//constable:pure function spawns goroutine"
}

func PureWritesGlobal(name string) string {
	return fmt.Sprintf("//constable:pure function writes global %s", name)
}

func PureCalls(qualified string) string {
	return fmt.Sprintf("//constable:pure function calls %s", qualified)
}

func PureReadsVar(qualified string) string {
	return fmt.Sprintf("//constable:pure function reads %s", qualified)
}

func UnusedFunction(name string) string {
	return fmt.Sprintf("unused unexported function %s is never used", name)
}

func UnusedType(name string) string {
	return fmt.Sprintf("unused unexported type %s is never used", name)
}

func UnusedVariable(name string) string {
	return fmt.Sprintf("unused unexported variable %s is never used", name)
}

func UnusedConstant(name string) string {
	return fmt.Sprintf("unused unexported constant %s is never used", name)
}

func UnmodifiedVariable(name string) string {
	return fmt.Sprintf("variable %s is never modified and should be a constant", name)
}

func TestPackageMismatch(whiteboxFile, blackboxFile, basePkg string) string {
	return fmt.Sprintf(
		"whitebox tests should go in %s and use 'package %s'; blackbox tests should go in %s and use 'package %s_test'",
		whiteboxFile, basePkg, blackboxFile, basePkg,
	)
}

func InternalTestFileShouldBeRenamed(currentFile, blackboxFile, basePkg string) string {
	return fmt.Sprintf("%s uses 'package %s_test' and should be renamed to %s", currentFile, basePkg, blackboxFile)
}

func InternalTestFileCanBeBlackbox(currentFile, blackboxFile, basePkg string) string {
	return fmt.Sprintf("%s does not need internal access; rename to %s and use 'package %s_test'", currentFile, blackboxFile, basePkg)
}

func TestFileCanBeBlackbox(currentFile, basePkg string) string {
	return fmt.Sprintf("%s can be a blackbox test and should use 'package %s_test'", currentFile, basePkg)
}
