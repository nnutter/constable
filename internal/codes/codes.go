// Package codes declares the closed set of diagnostic codes that constable
// reports.
//
// An analyzer names the code that it reports, so the code and the analyzer
// cannot disagree. The set is closed, so an analyzer cannot report a code that
// constable does not publish, and the guidance for a code lives in the skill
// package at "diagnostics/<analyzer>/<code>.md".
package codes

import "fmt"

// Code is one diagnostic code.
//
// Code is a sum type. The interface is sealed, and this package declares every
// variant, so a type switch over Code covers the whole set and constable's own
// sumtype check reports a switch that leaves out a variant.
//
//sumtype:decl
type Code interface {
	isCode()
}

// ComplexityExceedsLimit reports a function that has more branches than the
// complexity limit allows.
type ComplexityExceedsLimit struct{}

func (ComplexityExceedsLimit) isCode() {}

// ErrcheckUncheckedError reports a call that returns an error, where the code
// does not check the error.
type ErrcheckUncheckedError struct{}

func (ErrcheckUncheckedError) isCode() {}

// LeanUnusedDeclaration reports an unexported declaration that the package
// never uses.
type LeanUnusedDeclaration struct{}

func (LeanUnusedDeclaration) isCode() {}

// MethodicalMethodPlacement reports a method that does not sit next to its
// type, or a set of methods that is not in name order.
type MethodicalMethodPlacement struct{}

func (MethodicalMethodPlacement) isCode() {}

// NilawayPotentialNilPanic reports a nil value that flows to a point that
// dereferences it.
type NilawayPotentialNilPanic struct{}

func (NilawayPotentialNilPanic) isCode() {}

// NonmutatingMutatesCallerState reports a non-mutating function that writes to
// data that the caller owns.
type NonmutatingMutatesCallerState struct{}

func (NonmutatingMutatesCallerState) isCode() {}

// PredicatesUsePredicateFunction reports a compound condition that names a
// variable where a predicate function states the fact.
type PredicatesUsePredicateFunction struct{}

func (PredicatesUsePredicateFunction) isCode() {}

// PureCallsClock reports a pure function that reads the clock.
type PureCallsClock struct{}

func (PureCallsClock) isCode() {}

// PureCallsOS reports a pure function that reads the environment or performs
// I/O through the os package.
type PureCallsOS struct{}

func (PureCallsOS) isCode() {}

// PureCallsOutput reports a pure function that prints.
type PureCallsOutput struct{}

func (PureCallsOutput) isCode() {}

// PureCallsRandom reports a pure function that takes a random number.
type PureCallsRandom struct{}

func (PureCallsRandom) isCode() {}

// PureMutatesCallerState reports a pure function that writes to data that the
// caller owns.
type PureMutatesCallerState struct{}

func (PureMutatesCallerState) isCode() {}

// PureReadsAmbientValue reports a pure function that reads a value that the
// process supplies.
type PureReadsAmbientValue struct{}

func (PureReadsAmbientValue) isCode() {}

// PureSpawnsGoroutine reports a pure function that starts a goroutine.
type PureSpawnsGoroutine struct{}

func (PureSpawnsGoroutine) isCode() {}

// PureWritesGlobal reports a pure function that writes to a package-level
// variable.
type PureWritesGlobal struct{}

func (PureWritesGlobal) isCode() {}

// SumtypeMissingCases reports a type switch over a sum type that omits a
// variant.
type SumtypeMissingCases struct{}

func (SumtypeMissingCases) isCode() {}

// TestifyUseAssert reports a testing failure call that testify's assert
// package replaces.
type TestifyUseAssert struct{}

func (TestifyUseAssert) isCode() {}

// TestifyUseRequire reports a testing failure call that testify's require
// package replaces.
type TestifyUseRequire struct{}

func (TestifyUseRequire) isCode() {}

// TestifylintMisuse reports a test that misuses testify.
type TestifylintMisuse struct{}

func (TestifylintMisuse) isCode() {}

// TestpackageCanBeBlackbox reports a test that can move to the blackbox
// package.
type TestpackageCanBeBlackbox struct{}

func (TestpackageCanBeBlackbox) isCode() {}

// TestpackageInternalFileCanBeBlackbox reports an internal test file that does
// not use internal access.
type TestpackageInternalFileCanBeBlackbox struct{}

func (TestpackageInternalFileCanBeBlackbox) isCode() {}

// TestpackageInternalFileIsBlackbox reports an internal test file that
// declares the blackbox package.
type TestpackageInternalFileIsBlackbox struct{}

func (TestpackageInternalFileIsBlackbox) isCode() {}

// TestpackagePackageMismatch reports a test file whose package declaration
// does not match its name.
type TestpackagePackageMismatch struct{}

func (TestpackagePackageMismatch) isCode() {}

// UnmodifiedShouldBeConstant reports a variable that is never modified and can
// be a constant.
type UnmodifiedShouldBeConstant struct{}

func (UnmodifiedShouldBeConstant) isCode() {}

// entries pairs every code with its short code, in the order of its analyzer
// and its short code. It is the one list that Name and All read, so a variant
// and its name cannot disagree.
var entries = []struct {
	code Code
	name string
}{
	{ComplexityExceedsLimit{}, "exceeds-limit"},
	{ErrcheckUncheckedError{}, "unchecked-error"},
	{LeanUnusedDeclaration{}, "unused-declaration"},
	{MethodicalMethodPlacement{}, "method-placement"},
	{NilawayPotentialNilPanic{}, "potential-nil-panic"},
	{NonmutatingMutatesCallerState{}, "mutates-caller-state"},
	{PredicatesUsePredicateFunction{}, "use-predicate-function"},
	{PureCallsClock{}, "calls-clock"},
	{PureCallsOS{}, "calls-os"},
	{PureCallsOutput{}, "calls-output"},
	{PureCallsRandom{}, "calls-random"},
	{PureMutatesCallerState{}, "mutates-caller-state"},
	{PureReadsAmbientValue{}, "reads-ambient-value"},
	{PureSpawnsGoroutine{}, "spawns-goroutine"},
	{PureWritesGlobal{}, "writes-global"},
	{SumtypeMissingCases{}, "missing-cases"},
	{TestifyUseAssert{}, "use-assert"},
	{TestifyUseRequire{}, "use-require"},
	{TestifylintMisuse{}, "misuse"},
	{TestpackageCanBeBlackbox{}, "can-be-blackbox"},
	{TestpackageInternalFileCanBeBlackbox{}, "internal-file-can-be-blackbox"},
	{TestpackageInternalFileIsBlackbox{}, "internal-file-is-blackbox"},
	{TestpackagePackageMismatch{}, "package-mismatch"},
	{UnmodifiedShouldBeConstant{}, "should-be-constant"},
}

// Name returns the short code of c, such as "exceeds-limit".
//
// A diagnostic carries the short code after its analyzer name, as
// "complexity/exceeds-limit". A variant without a name is a defect that no run
// can handle, and the analyzers' tests reach it.
func Name(c Code) string {
	for _, entry := range entries {
		if entry.code == c {
			return entry.name
		}
	}
	panic(fmt.Sprintf("codes: Name does not know %T", c))
}

// All returns every code, in the order of its analyzer and its short code.
func All() []Code {
	all := make([]Code, len(entries))
	for i, entry := range entries {
		all[i] = entry.code
	}
	return all
}
