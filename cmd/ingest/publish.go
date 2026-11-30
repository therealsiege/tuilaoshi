package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/remote"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// publish uploads wiki/private/courses to the game's server with this
// Mac's pairing (tuilaoshi -pair), sending only files whose hash the
// server doesn't have, so the phone can download the course. It prints
// counts only.
func publish(wikiDir string, prune bool, sessionPath string) error {
	saved, err := remote.LoadSaved(sessionPath)
	if err != nil {
		return err
	}
	if saved == nil {
		return fmt.Errorf("this Mac isn't paired with the server: on the phone, Settings › Pair a Mac, then run tuilaoshi -pair CODE")
	}
	root := filepath.Join(wikiDir, wiki.PrivateCoursesDir)
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return fmt.Errorf("no courses at %s: ingest one first", root)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	last := time.Time{}
	r, err := saved.Client().Publish(ctx, root, prune, func(done, total int) {
		if time.Since(last) > 2*time.Second || done == total {
			fmt.Fprintf(os.Stderr, "\rpublish: %d/%d files", done, total)
			last = time.Now()
		}
	})
	fmt.Fprintln(os.Stderr)
	fmt.Printf("published to %s: %d uploaded, %d unchanged, %d deleted, %d skipped (not a course file)\n",
		saved.Base, r.Uploaded, r.Unchanged, r.Deleted, r.Skipped)
	return err
}
