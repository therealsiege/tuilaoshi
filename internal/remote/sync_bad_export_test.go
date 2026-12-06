package remote

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

const badDoc = "{not: [yaml"

func reviewedStore(t *testing.T) *wiki.Store {
	t.Helper()
	s := wiki.NewStore(oneCardWiki(t))
	s.Progress = t.TempDir()
	t.Cleanup(func() { _ = s.Close() }) //nolint:errcheck // test
	cards, err := s.DrillableCards()
	if err != nil || len(cards) != 1 {
		t.Fatalf("cards = %v, %v", cards, err)
	}
	if err := s.RecordReview(&cards[0], model.DrillDifficulty(2), time.Now()); err != nil {
		t.Fatal(err)
	}
	return s
}

// Another device's export that won't import doesn't keep this device's
// progress from the server: it uploads, and the bad export is reported.
func TestAnotherDevicesBadExportDoesntStopTheUpload(t *testing.T) {
	f := &fakeServer{exports: map[string]map[string]string{"broken": {"updated.yaml": badDoc}}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	err := (Client{Base: srv.URL, Token: "token-iphone"}).Sync(context.Background(), reviewedStore(t), "iphone")
	var failed wiki.FolderErrors
	if !errors.As(err, &failed) || failed["broken"] == nil {
		t.Errorf("sync error %v: want the broken export reported", err)
	}
	if len(f.exports["iphone"]) == 0 {
		t.Error("the phone's progress wasn't uploaded past the broken export")
	}
}

// This device's own earlier export that won't import stops the upload,
// which would replace it and lose what it holds.
func TestABadEarlierExportOfThisDeviceStopsTheUpload(t *testing.T) {
	f := &fakeServer{
		exports: map[string]map[string]string{"iphone": {"updated.yaml": badDoc}},
		updated: map[string]string{"iphone": "write 0"},
	}
	srv := httptest.NewServer(f)
	defer srv.Close()
	if err := (Client{Base: srv.URL, Token: "token-iphone"}).Sync(context.Background(), reviewedStore(t), "iphone"); err == nil {
		t.Error("no error for an earlier export that won't import")
	}
	if f.writes != 0 {
		t.Error("the upload replaced an earlier export it couldn't merge")
	}
}
