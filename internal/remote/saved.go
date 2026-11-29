package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Saved is a Mac's pairing with the game's server, kept in
// ~/.config/tuilaoshi/session.json, readable only by the learner. The
// game syncs through it, and cmd/ingest publishes the course with it.
type Saved struct {
	Base   string `json:"base"`
	Token  string `json:"token"`
	Device string `json:"device"`
}

// Client is the saved pairing as a client of the server.
func (s Saved) Client() Client { return Client{Base: s.Base, Token: s.Token} }

// SavedPath is where the pairing is kept.
func SavedPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "tuilaoshi", "session.json"), err
}

// LoadSaved reads the pairing at path, or nil when there is none.
func LoadSaved(path string) (*Saved, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s Saved
	if err := json.Unmarshal(data, &s); err != nil || s.Token == "" || s.Base == "" {
		return nil, fmt.Errorf("%s is damaged; pair again with -pair", path)
	}
	return &s, nil
}

// Save writes the pairing to path, readable only by its owner.
func (s Saved) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
