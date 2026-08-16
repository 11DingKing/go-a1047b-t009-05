package worker

import (
	"context"
	"testing"
	"time"

	"github.com/ejinagrid/ejinagrid/internal/domain"
)

// TestWorkerEscalatesOnlyLevelOneAnomalies leaves one anomaly of each severity
// unacknowledged well past the 15-minute acknowledgement deadline and runs a
// background pass. Only the critical anomaly carries that deadline, so only it
// may be escalated; the major and minor reports must stay as reported.
func TestWorkerEscalatesOnlyLevelOneAnomalies(t *testing.T) {
	d, clk, _ := newTestDispatch(t)
	for _, id := range []string{"c2", "c3"} {
		if err := d.Store.SaveCabin(domain.NewCabin(id, "Cabin "+id, "site", 1000, clk.Now())); err != nil {
			t.Fatalf("seed cabin %s: %v", id, err)
		}
	}

	critical, err := d.ReportAnomaly("c1", domain.Level1, "cell overtemperature", "ops")
	if err != nil {
		t.Fatalf("report level 1: %v", err)
	}
	major, err := d.ReportAnomaly("c2", domain.Level2, "cooling fan degraded", "ops")
	if err != nil {
		t.Fatalf("report level 2: %v", err)
	}
	minor, err := d.ReportAnomaly("c3", domain.Level3, "dust accumulation", "ops")
	if err != nil {
		t.Fatalf("report level 3: %v", err)
	}

	clk.Advance(16 * time.Minute)

	w := New(d, d.Store, clk, time.Second)
	rep, err := w.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("runonce: %v", err)
	}
	if rep.EscalatedAnomalies != 1 {
		t.Fatalf("escalated = %d, want 1 (only the critical anomaly)", rep.EscalatedAnomalies)
	}

	got, err := d.Anomaly(critical.ID)
	if err != nil {
		t.Fatalf("load critical: %v", err)
	}
	if got.State != domain.AnomalyEscalated || !got.Escalated {
		t.Fatalf("critical anomaly = %s escalated=%v, want escalated", got.State, got.Escalated)
	}

	for _, a := range []*domain.Anomaly{major, minor} {
		stored, err := d.Anomaly(a.ID)
		if err != nil {
			t.Fatalf("load %s: %v", a.ID, err)
		}
		if stored.State != domain.AnomalyReported || stored.Escalated {
			t.Errorf("level-%s anomaly %s = %s escalated=%v, want reported and not escalated",
				stored.Level, stored.ID, stored.State, stored.Escalated)
		}
	}
}
