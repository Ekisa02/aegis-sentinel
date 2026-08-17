package http

import "testing"

func TestParseTimeRFC3339(t *testing.T) {
	if _, ok := parseTimeRFC3339("2024-01-01T00:00:00Z"); !ok { t.Fatal("expected valid time") }
	if _, ok := parseTimeRFC3339("bad"); ok { t.Fatal("expected invalid time") }
}
