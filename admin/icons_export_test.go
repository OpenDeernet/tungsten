package admin

import "slices"

// IconNames is iconNames in order, for the tests.
func IconNames() []string { return slices.Sorted(slices.Values(iconNames)) }
