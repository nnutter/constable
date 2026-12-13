package p // want "whitebox tests should go in linux_internal_test.go and use 'package p'; blackbox tests should go in linux_test.go and use 'package p_test'"

import "testing"

// In Go 1.4+, a filename only gets an automatic GOOS/GOARCH build constraint
// when there is a non-empty prefix before the first underscore. Because
// linux_test.go has no such prefix, "linux" is its base name rather than an OS
// suffix, so the whitebox equivalent is linux_internal_test.go (not
// internal_linux_test.go, which would restrict the file to Linux).
func TestLinuxFilename(t *testing.T) { secret() }
