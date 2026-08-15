package weather

import (
	"testing"

	"CableMend/internal/config"
	"CableMend/internal/model"
)

// tailSeries builds one observation per hour from the given wave heights, all of
// them within the wind and visibility limits.
func tailSeries(systemID string, start model.UTCTime, waves []float64) []model.Observation {
	out := make([]model.Observation, 0, len(waves))
	for i, wave := range waves {
		out = append(out, model.Observation{
			SystemID:     systemID,
			HourStart:    start.AddHours(float64(i)),
			WaveHeightM:  wave,
			WindSpeedKn:  12,
			VisibilityKm: 10,
			Source:       "TEST",
		})
	}
	return out
}

// TestSelectedWindowOnlyUsesWorkableHours pins the selected working window to the
// run that hosts it: every hour inside the window must be a workable observation
// hour, and the window must not extend past the end of its host run.
func TestSelectedWindowOnlyUsesWorkableHours(t *testing.T) {
	cfg := config.Default()
	start := model.MustParseUTC("2026-03-10T00:00:00Z")
	// Four calm hours, two hours of heavy sea, then six calm hours.
	waves := []float64{1, 1, 1, 1, 4, 4, 1, 1, 1, 1, 1, 1}
	notBefore := model.MustParseUTC("2026-03-10T02:00:00Z")

	analysis, err := Analyze(cfg, "SYS-T", tailSeries("SYS-T", start, waves), LimitsFor(cfg, 0), 4, notBefore, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sel := analysis.Selection
	if !sel.Found {
		t.Fatalf("expected a window, reason %q", sel.Reason)
	}
	if sel.Window.Start.Before(sel.RunStart) {
		t.Fatalf("window start %s precedes its host run start %s", sel.Window.Start, sel.RunStart)
	}
	if sel.Window.End.After(sel.RunEnd) {
		t.Fatalf("window %s..%s runs past the host run end %s", sel.Window.Start, sel.Window.End, sel.RunEnd)
	}
	for _, h := range analysis.Hours {
		overlaps := h.End.After(sel.Window.Start) && h.Start.Before(sel.Window.End)
		if overlaps && !h.Workable {
			t.Fatalf("hour %s is inside the selected window %s..%s but is not workable (%s)",
				h.Start, sel.Window.Start, sel.Window.End, h.Reason)
		}
	}
	if sel.Window.Start.String() != "2026-03-10T06:00:00Z" {
		t.Fatalf("window start = %s, want the calm run that can host the whole job", sel.Window.Start)
	}
	if sel.Window.End.String() != "2026-03-10T10:00:00Z" {
		t.Fatalf("window end = %s", sel.Window.End)
	}
	if sel.Window.MaxWaveHeightM > cfg.Weather.MaxWaveHeightM {
		t.Fatalf("selected window reports wave height %v above the limit", sel.Window.MaxWaveHeightM)
	}

	// A run whose remaining tail is exactly the required duration must still be used.
	calm := []float64{1, 1, 1, 1, 1, 1, 1, 1}
	exact, err := Analyze(cfg, "SYS-T", tailSeries("SYS-T", start, calm), LimitsFor(cfg, 0), 4,
		model.MustParseUTC("2026-03-10T04:00:00Z"), false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exact.Selection.Found {
		t.Fatalf("expected an exactly fitting tail to be usable, reason %q", exact.Selection.Reason)
	}
	if exact.Selection.Window.Start.String() != "2026-03-10T04:00:00Z" {
		t.Fatalf("window start = %s, want the not-before instant", exact.Selection.Window.Start)
	}
	if exact.Selection.Window.End.String() != "2026-03-10T08:00:00Z" {
		t.Fatalf("window end = %s, want the end of the run", exact.Selection.Window.End)
	}
}
