package mobile

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/remote"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The course content the phone downloads from the game's server (lessons,
// dialogues, words, grammar, audio) lives in the app's own container,
// progressDir/content, laid out like the wiki and read over the bundle's
// copy (wiki.Store.Content). The first download goes to content.partial
// and becomes content only once whole, so a half-finished first download
// never hides the bundled course.

func contentDir(progressDir string) string { return filepath.Join(progressDir, "content") }

// ContentProgress hears how far a download has got, in files.
type ContentProgress interface {
	Progress(done, total int)
}

// Errors DownloadContent returns, for the app to word: signed out (the
// session has lapsed or was refused), not allowed (the account isn't on
// the server's allow list), offline (the server can't be reached).
var (
	errSignedOut  = errors.New("signed out: sign in again to download the course")
	errNotAllowed = errors.New("this account isn't allowed the course content")
	errOffline    = errors.New("offline: couldn't reach the server")
)

// DownloadContent brings the phone's copy of the course content level
// with the server, fetching only files whose hash changed, and returns
// what it did as JSON (downloaded, unchanged, removed, total, bytes).
// progress may be nil.
func (c *Core) DownloadContent(server, token string, progress ContentProgress) (string, error) {
	if token == "" {
		return "", errSignedOut
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	final := contentDir(c.progress)
	root := final
	if _, err := os.Stat(final); os.IsNotExist(err) {
		root = final + ".partial"
	}
	var hear remote.Progress
	if progress != nil {
		hear = progress.Progress
	}
	client := remote.Client{Base: server, Token: token}
	defer c.store.PagesChanged() // whatever arrived is listed afresh
	r, err := client.Download(ctx, filepath.Join(root, filepath.FromSlash(wiki.PrivateCoursesDir)), hear)
	if err != nil {
		return "", contentError(err)
	}
	if root != final {
		if err := os.Rename(root, final); err != nil {
			return "", err
		}
	}
	// New courses may change the regions, so the road is read afresh; a
	// download that changed nothing keeps what's open on it (a crossing
	// already paid for, a gate pass).
	if root != final || r.Downloaded+r.Removed > 0 {
		c.forgetRoad()
	}
	data, err := json.Marshal(r)
	return string(data), err
}

// contentError words a download's failure for the app.
func contentError(err error) error {
	var se *remote.StatusError
	if errors.As(err, &se) {
		switch se.Code {
		case 401:
			return errSignedOut
		case 403:
			return errNotAllowed
		}
		return err
	}
	var ue *url.Error
	var ne net.Error
	if errors.As(err, &ue) || errors.As(err, &ne) {
		return errOffline
	}
	return err
}

// HasDownloadedContent reports whether the phone has a whole download of
// the course content (else it reads the bundle's copy).
func (c *Core) HasDownloadedContent() bool {
	info, err := os.Stat(contentDir(c.progress))
	return err == nil && info.IsDir()
}

// PagesChanged says page files arrived by a way other than DownloadContent,
// so the engine lists the wiki afresh: the phone's store keeps its page
// list in memory (wiki.Store.Fixed).
func (c *Core) PagesChanged() { c.store.PagesChanged() }
