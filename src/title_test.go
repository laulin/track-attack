package main

import (
	"runtime"
	"testing"
)

func TestBuildLabel(t *testing.T) {
	base := "2026-12-23 · " + runtime.GOOS + "/" + runtime.GOARCH + " · abc1234"
	for _, tc := range []struct{ tag, want string }{
		{"", base},
		{"v1.2.3", base + " · v1.2.3"},
		{"release/1.2-rc1", base + " · release/1.2-rc1"},
	} {
		if got := formatBuildLabel("2026-12-23", "abc1234", tc.tag); got != tc.want {
			t.Errorf("tag %q: got %q, want %q", tc.tag, got, tc.want)
		}
	}
}
