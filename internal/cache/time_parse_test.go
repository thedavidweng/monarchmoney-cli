package cache

import (
	"testing"
	"time"
)

func TestParseRFC3339FastMatchesTimeParse(t *testing.T) {
	inputs := []string{
		"2026-01-01T00:00:00Z",
		"2024-02-29T23:59:59Z",
		"2026-02-29T00:00:00Z",
		"2026-04-31T00:00:00Z",
		"2026-00-01T00:00:00Z",
		"2026-13-01T00:00:00Z",
		"2026-01-00T00:00:00Z",
		"2026-01-32T00:00:00Z",
		"2026-01-01T24:00:00Z",
		"2026-01-01T00:60:00Z",
		"2026-01-01T00:00:60Z",
		"2026-01-01T00:00:00+02:00",
		"not-a-time",
	}
	for _, input := range inputs {
		got, gotErr := parseRFC3339Fast(input)
		want, wantErr := time.Parse(time.RFC3339, input)
		if (gotErr != nil) != (wantErr != nil) {
			t.Fatalf("parseRFC3339Fast(%q) error = %v, want %v", input, gotErr, wantErr)
		}
		if gotErr == nil && !got.Equal(want) {
			t.Fatalf("parseRFC3339Fast(%q) = %v, want %v", input, got, want)
		}
	}
}
