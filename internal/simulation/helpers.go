package simulation

import "strconv"

// itoa/ftoa are tiny formatting helpers for event details (no fmt needed
// in the hot tick path for the common cases).
func itoa(v int) string { return strconv.Itoa(v) }

func ftoa(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }
