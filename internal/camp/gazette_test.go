package camp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

func TestPrintGazetteByClaudeOrTheClerk(t *testing.T) {
	now := time.Date(2026, 11, 24, 20, 0, 0, 0, time.Local)
	fail := func(context.Context, string) (string, string, error) { return "", "", errors.New("no voice") }
	store := wiki.NewStore(t.TempDir())
	g, missed, err := PrintGazette(t.Context(), store, fail, now)
	if err != nil || missed == nil || !g.ByHand || g.Text == "" {
		t.Fatalf("when Claude fails the clerk sets it: %+v %v %v", g, missed, err)
	}

	store = wiki.NewStore(t.TempDir())
	calls := 0
	write := func(_ context.Context, facts string) (string, string, error) {
		calls++
		if facts == "" {
			t.Error("no facts")
		}
		return "本报讯。", "Our report.", nil
	}
	g, missed, err = PrintGazette(t.Context(), store, write, now)
	if err != nil || missed != nil || g.ByHand || g.Text != "本报讯。" {
		t.Fatalf("Claude's issue: %+v %v %v", g, missed, err)
	}
	if g, missed, err = PrintGazette(t.Context(), store, write, now); err != nil || missed != nil || calls != 1 || g.Text != "本报讯。" {
		t.Errorf("the week's issue should be kept, not written again: %d calls, %v", calls, err)
	}
}

func TestAWeekWithOnlyAnUnmaskingIsNotQuiet(t *testing.T) {
	now := time.Date(2026, 11, 25, 20, 0, 0, 0, time.Local) // a Wednesday
	monday := journey.WeekStart(now)
	town := journey.Towns()[0]
	store := wiki.NewStore(t.TempDir())
	// Unmasked last week; the town's rumour settled again this week, so
	// the settled days no longer show last week's.
	if err := store.AddDeed(wiki.Deed{Date: monday.AddDate(0, 0, -3).Format("2006-01-02"), Kind: wiki.DeedUnmask, Town: town.ID, What: "老农"}); err != nil {
		t.Fatal(err)
	}
	if err := store.SettleMystery(town.ID, now, wiki.Wallet{}); err != nil {
		t.Fatal(err)
	}
	f, err := GatherFacts(store, monday)
	if err != nil || len(f.Unmasked) != 1 || len(f.Mysteries) != 0 {
		t.Fatalf("facts %+v, %v", f, err)
	}
	zh, en := ComposeGazette(f)
	if !strings.Contains(en, "Fiery Eyes") || strings.Contains(en, "quiet") || strings.Contains(zh, "平静") {
		t.Errorf("issue:\n%s\n%s", zh, en)
	}
	if zh, en = ComposeGazette(Facts{}); !strings.Contains(en, "quiet") || !strings.Contains(zh, "平静") {
		t.Errorf("a week with nothing is quiet:\n%s\n%s", zh, en)
	}
}
