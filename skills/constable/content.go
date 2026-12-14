// Package constable publishes the diagnostic codes of the constable command
// and the repair guidance for each code.
//
// The command embeds this package, so a code and its guidance travel with the
// analyzer that reports it. The constable skill reads the guidance through
// "constable explain".
package constable

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/nnutter/constable/internal/codes"
)

// diagnosticsRoot is the embedded folder that holds one file per code, at
// "<analyzer>/<code>.md".
const diagnosticsRoot = "diagnostics"

//go:embed diagnostics
var embedded embed.FS

// Code is one diagnostic code and its guidance.
type Code struct {
	// ID is the full identifier, "<analyzer>/<code>".
	ID string
	// Analyzer is the analyzer that reports the code.
	Analyzer string
	// Name is the code without the analyzer prefix.
	Name string
	// Summary is one line that states the problem.
	Summary string
	// Guide is the repair guidance, as Markdown.
	Guide string
}

// List returns every diagnostic code, sorted by identifier.
func List() []Code {
	return slices.Clone(catalog())
}

// catalog reads the embedded files one time.
var catalog = sync.OnceValue(func() []Code {
	codes, err := readCodes()
	if err != nil {
		// The guidance is part of the binary, so a read error is a build
		// defect, not a condition that a run can handle.
		panic(err)
	}
	slices.SortFunc(codes, compareIDs)
	return codes
})

func compareIDs(a, b Code) int {
	return strings.Compare(a.ID, b.ID)
}

func readCodes() ([]Code, error) {
	var codes []Code
	err := fs.WalkDir(embedded, diagnosticsRoot, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(name, ".md") {
			return nil
		}
		data, readErr := embedded.ReadFile(name)
		if readErr != nil {
			return readErr
		}
		codes = append(codes, newCode(name, string(data)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func newCode(filename, text string) Code {
	guide := strings.TrimSpace(text)
	name := strings.TrimSuffix(path.Base(filename), ".md")
	analyzer := path.Base(path.Dir(filename))
	return Code{
		ID:       analyzer + "/" + name,
		Analyzer: analyzer,
		Name:     name,
		Summary:  summary(guide),
		Guide:    guide,
	}
}

// summary returns the first line of guide that is not blank and not a
// heading, so a fragment states its problem directly below its title.
func summary(guide string) string {
	for line := range strings.SplitSeq(guide, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		return line
	}
	return ""
}

// Lookup returns the codes that names request, in request order.
//
// A name is a full "<analyzer>/<code>" identifier, or a bare analyzer name
// that expands to every code of that analyzer. A repeated code appears once.
// When a name is unknown, Lookup returns no codes and an error that names
// every unknown name.
func Lookup(names []string) ([]Code, error) {
	codes := make([]Code, 0, len(names))
	seen := make(map[string]bool)
	unknown := make([]string, 0, len(names))
	for _, name := range names {
		matched := matching(name)
		if len(matched) == 0 {
			unknown = append(unknown, name)
			continue
		}
		for _, code := range matched {
			if seen[code.ID] {
				continue
			}
			seen[code.ID] = true
			codes = append(codes, code)
		}
	}
	if len(unknown) > 0 {
		return nil, unknownError(unknown)
	}
	return codes, nil
}

// matching returns the codes that name asks for, which is one code for an
// identifier and every code of the analyzer for a bare analyzer name.
func matching(name string) []Code {
	var matched []Code
	for _, code := range List() {
		if matches(code, name) {
			matched = append(matched, code)
		}
	}
	return matched
}

func matches(code Code, name string) bool {
	if code.ID == name {
		return true
	}
	return code.Analyzer == name
}

func unknownError(names []string) error {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = strconv.Quote(name)
	}
	if len(names) == 1 {
		return fmt.Errorf("unknown diagnostic code %s", quoted[0])
	}
	return fmt.Errorf("unknown diagnostic codes %s", strings.Join(quoted, ", "))
}

// defaultCodes names the code of an analyzer that reports one kind of
// diagnostic and records no usable category.
var defaultCodes = map[string]codes.Code{
	"errcheck":    codes.ErrcheckUncheckedError{},
	"nilaway":     codes.NilawayPotentialNilPanic{},
	"sumtype":     codes.SumtypeMissingCases{},
	"testifylint": codes.TestifylintMisuse{},
}

// Compose returns the full identifier of a diagnostic that analyzer reports
// with category.
//
// An embedded analyzer leaves Category empty, or records its own name there,
// because the analysis driver reserves that field for its own purpose.
// Compose falls back to the one code that such an analyzer reports.
func Compose(analyzer, category string) string {
	if isOwnCode(analyzer, category) {
		return analyzer + "/" + category
	}
	code, ok := defaultCodes[analyzer]
	if !ok {
		return analyzer
	}
	return analyzer + "/" + codes.Name(code)
}

// isOwnCode reports whether category is the constable code of analyzer rather
// than a value that the analysis driver needs.
func isOwnCode(analyzer, category string) bool {
	if category == "" {
		return false
	}
	return category != analyzer
}
