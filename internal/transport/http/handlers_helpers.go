package http

import (
	"strings"
	"time"
)

// helper functions isolated for testing/reuse

func parseTimeRFC3339(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil { return time.Time{}, false }
	return t, true
}
