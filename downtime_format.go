package main

import (
	"fmt"
	"strings"
)

func formatDowntime(seconds int64) string {
	if seconds <= 0 {
		return "0 сек."
	}
	parts := make([]string, 0, 4)
	for _, unit := range []struct {
		size int64
		label string
	}{
		{86400, "д."},
		{3600, "ч."},
		{60, "мин."},
		{1, "сек."},
	} {
		if n := seconds / unit.size; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, unit.label))
		}
		seconds %= unit.size
	}
	return strings.Join(parts, " ")
}
