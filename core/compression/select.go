// Package compression selects relevant turns without changing their order.
package compression

import "github.com/chadcoulter/vre-multi/core/contract"

// Select prefers turns on the requested axis, breaking ties by recency. It
// fills spare slots with the newest other turns, then returns oldest first.
func Select(history []contract.Message, axis uint8, limit int) []contract.Message {
	n := min(limit, len(history))
	if n <= 0 {
		return nil
	}
	matches := 0
	for _, m := range history {
		if m.Axis == axis {
			matches++
			if matches == n {
				break
			}
		}
	}
	others := n - matches
	out := make([]contract.Message, n)
	pos := n
	for i := len(history) - 1; pos > 0; i-- {
		m := history[i]
		if m.Axis == axis {
			if matches == 0 {
				continue
			}
			matches--
		} else {
			if others == 0 {
				continue
			}
			others--
		}
		pos--
		out[pos] = m
	}
	return out
}
