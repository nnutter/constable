package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nnutter/constable/internal/report"
)

func TestMessages(t *testing.T) {
	assert.Equal(t, "//constable:nonmutating function mutates pointer parameter p", report.MutatesPointerParameter("p"))
	assert.Equal(t, "//constable:nonmutating method mutates receiver c", report.MutatesReceiver("c"))
	assert.Equal(t, "//constable:nonmutating function mutates parameter s", report.MutatesParameter("s"))
	assert.Equal(t, "//constable:nonmutating function deletes from map parameter m", report.DeletesFromMapParameter("m"))
	assert.Equal(t, "method B of type Split should be in same file as type definition", report.MethodShouldBeInSameFile("Split", "B"))
	assert.Equal(t, "method A of type Unsorted should be sorted before method B", report.MethodShouldBeSorted("Unsorted", "A", "B"))
	assert.Equal(t, "method B of type SplitByFunc should be grouped with method A", report.MethodShouldBeGrouped("SplitByFunc", "B", "A"))
	assert.Equal(t, "use testify/assert instead of testing.Error", report.UseTestifyInstead("Error", "assert"))
	assert.Equal(t, "use testify/require instead of testing.Fatal", report.UseTestifyInstead("Fatal", "require"))
	assert.Equal(t, "cyclomatic complexity 12 exceeds limit 10 (function F)", report.ComplexityExceedsLimit("F", 12, 10))
	assert.Equal(t, `use predicate function instead of "a" in compound conditional`, report.UsePredicateInstead("a"))
	assert.Equal(t, "whitebox tests should go in foo_internal_test.go and use 'package foo'; blackbox tests should go in foo_test.go and use 'package foo_test'", report.TestPackageMismatch("foo_internal_test.go", "foo_test.go", "foo"))
	assert.Equal(t, "foo_internal_test.go uses 'package foo_test' and should be renamed to foo_test.go", report.InternalTestFileShouldBeRenamed("foo_internal_test.go", "foo_test.go", "foo"))
	assert.Equal(t, "foo_internal_test.go does not need internal access; rename to foo_test.go and use 'package foo_test'", report.InternalTestFileCanBeBlackbox("foo_internal_test.go", "foo_test.go", "foo"))
	assert.Equal(t, "foo_test.go can be a blackbox test and should use 'package foo_test'", report.TestFileCanBeBlackbox("foo_test.go", "foo"))
}
