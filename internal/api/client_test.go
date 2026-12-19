package api

import (
	"net/http"
	"testing"
	"time"
)

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)

	for _, test := range []struct {
		name   string
		header string
		wait   time.Duration
	}{
		{"seconds", "45", 45 * time.Second},
		{"HTTP date", now.Add(2 * time.Minute).Format(http.TimeFormat), 2 * time.Minute},
		{"past date", now.Add(-time.Minute).Format(http.TimeFormat), 0},
		{"invalid header", "invalid", 0},
		{"overflow", "9223372036854775807", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if wait := retryAfter(test.header, now); wait != test.wait {
				t.Errorf("wait = %s, want %s", wait, test.wait)
			}
		})
	}
}
