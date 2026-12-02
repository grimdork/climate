package human

import (
	"fmt"
	"math"
)

// Float formats a floating-point number with the specified precision and returns the
// value using the same unit prefixes and casing as UInt so callers can rely on
// identical output for human-readable sizes.
//
// When si==true, uses 1000-based prefixes (k, M, G...) and a trailing "B" suffix
// (e.g. "1.5 MB"). When si==false, uses legacy binary/IEC behaviour with a
// lowercase kilo together with the "iB" suffix for 1024 ("kiB") and uppercase
// letters for larger prefixes ("MiB", "GiB"), matching UInt.
func Float(f float64, prec int, si bool) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return fmt.Sprintf("%.*f B", prec, f)
	}

	unit := 1024.0
	if si {
		unit = 1000.0
	}

	abs := math.Abs(f)

	// Under the unit size, show the raw number with a B suffix and respect whole numbers
	if abs < unit {
		if f == math.Trunc(f) {
			return fmt.Sprintf("%.0f B", f)
		}
		return fmt.Sprintf("%.*f B", prec, f)
	}

	exp := 0
	val := abs
	for val >= unit && exp < 6 {
		val /= unit
		exp++
	}
	if f < 0 {
		val = -val
	}

	prefixes := []string{"k", "M", "G", "T", "P", "E"}
	pre := prefixes[exp-1]
	suffix := "B"
	if !si {
		suffix = "iB"
	}

	// Match UInt behaviour: if value is whole, don't show decimals
	if val == math.Trunc(val) {
		return fmt.Sprintf("%.0f %s%s", val, pre, suffix)
	}

	// Otherwise honor the requested precision
	return fmt.Sprintf("%.*f %s%s", prec, val, pre, suffix)
}
