package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/remote"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// SyncDirEnv names the shared folder (iCloud Drive, say) progress is synced
// through: merged in at start, written out at quit.
const SyncDirEnv = "TUILAOSHI_SYNC_DIR"

// syncName is this Mac's folder name in the shared folder: its host name,
// or TUILAOSHI_SYNC_NAME when set (two wikis on one Mac need two names).
func syncName() string {
	if name := os.Getenv("TUILAOSHI_SYNC_NAME"); name != "" {
		return name
	}
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "mac"
	}
	return strings.TrimSuffix(strings.Split(name, ".")[0], ".local")
}

// ServerEnv names the game's server (web/), for pairing; DefaultServer is
// the deployed one.
const (
	ServerEnv     = "TUILAOSHI_SERVER"
	DefaultServer = "https://tuilaoshi.vercel.app"
)

// serverURL is the server to pair with: TUILAOSHI_SERVER, else the deployed one.
func serverURL() string {
	if s := os.Getenv(ServerEnv); s != "" {
		return s
	}
	return DefaultServer
}

// loadSession reads this Mac's pairing with the game's server
// (remote.SavedPath), or nil when this Mac isn't paired.
func loadSession() (*remote.Saved, error) {
	path, err := remote.SavedPath()
	if err != nil {
		return nil, err
	}
	return remote.LoadSaved(path)
}

// pair claims a code shown on the phone, so this Mac syncs through the
// game's server from now on.
func pair(base, code string) error {
	if base == "" {
		return fmt.Errorf("no server to pair with: pass -server or set %s", ServerEnv)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	got, err := remote.ClaimCode(ctx, base, strings.TrimSpace(code), syncName())
	if err != nil {
		return err
	}
	path, err := remote.SavedPath()
	if err != nil {
		return err
	}
	return remote.Saved{Base: base, Token: got.Token, Device: got.Device}.Save(path)
}

// syncProgress merges the other devices' progress in and writes this
// Mac's out: through the game's server once paired, else through the
// shared folder root, if any.
func syncProgress(dir, root string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	if s == nil && root == "" {
		return nil
	}
	store := wiki.NewStore(dir)
	defer store.Close() //nolint:errcheck // the sync error is the one to report
	if s != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		return remote.Client{Base: s.Base, Token: s.Token}.Sync(ctx, store, s.Device)
	}
	return store.Sync(root, syncName())
}
