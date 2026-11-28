package main

import "testing"

func TestFormatDowntime(t *testing.T) {
	for _, tc := range []struct {
		seconds int64
		want string
	}{
		{-1, "0 сек."},
		{0, "0 сек."},
		{35, "35 сек."},
		{59, "59 сек."},
		{60, "1 мин."},
		{125, "2 мин. 5 сек."},
		{3600, "1 ч."},
		{3601, "1 ч. 1 сек."},
		{3725, "1 ч. 2 мин. 5 сек."},
		{86400, "1 д."},
		{90065, "1 д. 1 ч. 1 мин. 5 сек."},
	} {
		if got := formatDowntime(tc.seconds); got != tc.want {
			t.Errorf("formatDowntime(%d) = %q; want %q", tc.seconds, got, tc.want)
		}
	}
}
