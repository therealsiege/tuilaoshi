package mobile

import (
	"testing"
	"time"
)

func TestSetTimeZoneMakesDatesLocal(t *testing.T) {
	was := time.Local
	defer func() { time.Local = was }()
	if err := SetTimeZone("America/Chicago"); err != nil {
		t.Fatal(err)
	}
	// 19:30 in Chicago is already the next day in UTC.
	at := time.Date(2026, 11, 29, 19, 30, 0, 0, time.Local)
	if got := at.Format("2006-01-02"); got != "2026-11-29" {
		t.Errorf("Chicago evening dated %s, want 2026-11-29", got)
	}
	if got := at.UTC().Format("2006-01-02"); got != "2026-11-30" {
		t.Errorf("the same moment in UTC is %s, want 2026-11-30", got)
	}
	if err := SetTimeZone("Not/AZone"); err == nil {
		t.Error("an unknown zone should be refused")
	}
}
