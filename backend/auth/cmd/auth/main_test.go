package main

import (
	"testing"
	"time"
)

func TestParseRefreshTTL(t *testing.T) {
	for _, sample := range []struct {
		value string
		want  time.Duration
	}{
		{"", 2 * time.Hour},
		{"30m", 30 * time.Minute},
		{"1s", time.Second},
		{"24h", 24 * time.Hour},
		{"500ms", 0},
		{"1.5s", 0},
		{"0s", 0},
		{"-1s", 0},
		{"25h", 0},
		{"10", 0},
	} {
		got, err := parseRefreshTTL(sample.value)
		if got != sample.want || (err == nil) != (sample.want != 0) {
			t.Errorf("parseRefreshTTL(%q) = (%v, %v), want %v", sample.value, got, err, sample.want)
		}
	}
}
