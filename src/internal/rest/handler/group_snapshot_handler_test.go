package handler

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseWindowParamDefaultsWhenNeitherIsSupplied(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/group/some-id/progress", nil)

	window, err := parseWindowParam(r, 1, 365)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if window != 24*time.Hour {
		t.Fatalf("expected the default of 1 day, got %s", window)
	}
}

func TestParseWindowParamRejectsBothDaysAndHours(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/group/some-id/progress?days=1&hours=6", nil)

	if _, err := parseWindowParam(r, 1, 365); err == nil {
		t.Fatal("expected an error when both days and hours are supplied")
	}
}

func TestParseWindowParamUsesDays(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/group/some-id/progress?days=7", nil)

	window, err := parseWindowParam(r, 1, 365)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if window != 7*24*time.Hour {
		t.Fatalf("expected 7 days, got %s", window)
	}
}

func TestParseWindowParamUsesHours(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/group/some-id/progress?hours=6", nil)

	window, err := parseWindowParam(r, 1, 365)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if window != 6*time.Hour {
		t.Fatalf("expected 6 hours, got %s", window)
	}
}

func TestParseWindowParamRejectsOutOfRangeHours(t *testing.T) {
	tests := []struct {
		name  string
		hours string
	}{
		{"zero", "0"},
		{"negative", "-1"},
		{"aboveMax", "8761"},
		{"nonNumeric", "soon"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/v1/group/some-id/progress?hours="+tt.hours, nil)
			if _, err := parseWindowParam(r, 1, 365); err == nil {
				t.Fatalf("expected hours=%s to be rejected", tt.hours)
			}
		})
	}
}

func TestParseWindowParamRejectsOutOfRangeDays(t *testing.T) {
	tests := []struct {
		name string
		days string
	}{
		{"zero", "0"},
		{"negative", "-1"},
		{"aboveMax", "366"},
		{"nonNumeric", "soon"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/v1/group/some-id/progress?days="+tt.days, nil)
			if _, err := parseWindowParam(r, 1, 365); err == nil {
				t.Fatalf("expected days=%s to be rejected", tt.days)
			}
		})
	}
}

func TestParseWindowParamAllowsMaxHours(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/group/some-id/progress?hours=8760", nil)

	window, err := parseWindowParam(r, 1, 365)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if window != 8760*time.Hour {
		t.Fatalf("expected 8760 hours, got %s", window)
	}
}
