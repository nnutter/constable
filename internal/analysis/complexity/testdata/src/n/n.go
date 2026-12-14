package n

// Each function here has 11 branches, one over the default limit of 10.

//nolint:complexity
func SuppressedAbove(x int, xs []int) int {
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}

func SuppressedTrailing(x int, xs []int) int { //nolint:complexity
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}

func SuppressedInside(x int, xs []int) int {
	//nolint:complexity
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}

func ReportedOther(x int, xs []int) int { //nolint:other // want "cyclomatic complexity 11 exceeds limit 10 \\(function ReportedOther\\)"
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}

func ReportedBare(x int, xs []int) int { //nolint // want "cyclomatic complexity 11 exceeds limit 10 \\(function ReportedBare\\)"
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}

func ReportedUnknown(x int, xs []int) int { //nolint:complexityX // want "cyclomatic complexity 11 exceeds limit 10 \\(function ReportedUnknown\\)"
	n := 0
	for range xs {
		n++
	}
	switch x {
	case 1:
		n++
	case 2:
		n++
	case 3:
		n++
	case 4:
		n++
	case 5:
		n++
	case 6:
		n++
	}
	if x > 0 && x < 10 || x > 20 {
		n++
	}
	return n
}
