// Package remote talks to the game's server (web/): signing in, pairing a
// device, and syncing progress. Sync carries each device's exported
// progress (wiki.Store.Export) up and every other device's down; the merge
// itself is the store's own (wiki.Store.Sync), run here on this device.
package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Client is a signed-in device: the server's base URL and this device's token.
type Client struct {
	Base  string
	Token string
	HTTP  *http.Client
}

// Session is what signing in or claiming a pairing code returns. Any Apple
// account may sign in and sync; Claude says whether this one is invited to
// the Claude features too.
type Session struct {
	Token     string `json:"token"`
	Device    string `json:"device"`
	ExpiresAt string `json:"expiresAt"`
	Claude    bool   `json:"claude"`
}

// callTimeout is how long a call may take, and how long a download may
// wait for its reply to begin.
var callTimeout = time.Minute

func (c Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: callTimeout}
}

// call sends a JSON request and decodes a JSON reply, turning the server's
// {error} replies into errors.
func (c Client) call(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	data, _, err := c.send(ctx, method, path, body, map[string]string{"Content-Type": "application/json"})
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(data, out)
}

// StatusError is a reply the server refused, with its status code: 401
// means sign in again, 403 that the account isn't allowed.
type StatusError struct {
	Code    int
	Message string
}

func (e *StatusError) Error() string { return "server: " + e.Message }

// send makes one request and returns the reply's body and headers,
// turning the server's {error} replies into a *StatusError.
func (c Client) send(ctx context.Context, method, path string, body []byte, headers map[string]string) ([]byte, http.Header, error) {
	return c.sendWith(ctx, c.http(), 0, method, path, body, headers)
}

// downloads fetches course files. It has no overall timeout: a big audio
// file over a slow phone link can take longer than callTimeout to arrive,
// so a download waits callTimeout only for its reply to begin, and its
// context bounds the rest.
var downloads = &http.Client{}

// download fetches one course file, as send does.
func (c Client) download(ctx context.Context, path string) ([]byte, error) {
	hc := c.HTTP
	if hc == nil {
		hc = downloads
	}
	data, _, err := c.sendWith(ctx, hc, callTimeout, "GET", path, nil, nil)
	return data, err
}

// sendWith is send over hc; replyWithin, when not 0, is how long to wait
// for the reply to begin.
func (c Client) sendWith(ctx context.Context, hc *http.Client, replyWithin time.Duration, method, path string, body []byte, headers map[string]string) ([]byte, http.Header, error) {
	var waiting *time.Timer
	if replyWithin > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()
		waiting = time.AfterFunc(replyWithin, cancel)
	}
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.Base, "/")+path, r)
	if err != nil {
		return nil, nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := hc.Do(req)
	if waiting != nil && !waiting.Stop() && err != nil {
		return nil, nil, fmt.Errorf("server: no reply in %v", replyWithin)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("server: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		msg := resp.Status
		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			msg = e.Error
		}
		return nil, nil, &StatusError{Code: resp.StatusCode, Message: msg}
	}
	return data, resp.Header, nil
}

// SignInWithApple trades an Apple identity token for this device's session.
func SignInWithApple(ctx context.Context, base, identityToken, device string) (Session, error) {
	var s Session
	err := Client{Base: base}.call(ctx, "POST", "/api/auth/apple", map[string]string{"identityToken": identityToken, "device": device}, &s)
	return s, err
}

// PairingCode asks for a short code another device can claim.
func (c Client) PairingCode(ctx context.Context) (code, expiresAt string, err error) {
	var r struct {
		Code      string `json:"code"`
		ExpiresAt string `json:"expiresAt"`
	}
	err = c.call(ctx, "POST", "/api/pair", nil, &r)
	return r.Code, r.ExpiresAt, err
}

// DeleteAccount deletes the account and everything the server keeps for it,
// from every device. The server refuses this token, and every other the
// account held, from then on; progress kept on the devices stays.
func (c Client) DeleteAccount(ctx context.Context) error {
	return c.call(ctx, "DELETE", "/api/account", nil, nil)
}

// ClaimCode trades a pairing code for this device's session.
func ClaimCode(ctx context.Context, base, code, device string) (Session, error) {
	var s Session
	err := Client{Base: base}.call(ctx, "POST", "/api/pair/claim", map[string]string{"code": code, "device": device}, &s)
	return s, err
}

// exportFile reports whether a path in an export travels: the export's
// YAML and reviews.csv, never anything under private/.
func exportFile(rel string) bool {
	rel = filepath.ToSlash(rel)
	return filepath.IsLocal(rel) && !strings.HasPrefix(rel, "private/") &&
		(rel == "reviews.csv" || strings.HasSuffix(rel, ".yaml"))
}

// export is one device's progress as the server keeps it.
type export struct {
	Device string            `json:"device"`
	Files  map[string]string `json:"files"`
}

// write puts an export's files in root/folder, for the store's merge.
func (e export) write(root, folder string) error {
	for rel, body := range e.Files {
		if !exportFile(rel) {
			return fmt.Errorf("sync: %s sent a file it shouldn't: %q", e.Device, rel)
		}
		path := filepath.Join(root, folder, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Sync merges every other device's progress from the server into store,
// then uploads this device's, as device. Every iPhone syncs under one name,
// so the export there may be another install's (this phone before a
// reinstall, or a second phone); then that is merged in too, before the
// upload replaces it.
func (c Client) Sync(ctx context.Context, store *wiki.Store, device string) error {
	var others struct {
		Devices []export `json:"devices"`
		Mine    string   `json:"mine"` // when device's export was last written; "" if never
	}
	if err := c.call(ctx, "GET", "/api/sync", nil, &others); err != nil {
		return err
	}
	root, err := os.MkdirTemp("", "tuilaoshi-sync-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)      //nolint:errcheck // a temp folder
	failed := wiki.FolderErrors{} // other devices' exports not merged in; reported after the upload
	for _, d := range others.Devices {
		if d.Device == device || !filepath.IsLocal(d.Device) || strings.ContainsAny(d.Device, `/\`) {
			continue
		}
		if err := d.write(root, d.Device); err != nil {
			failed[d.Device] = err
		}
	}
	earlier := device + "+earlier" // this device's export from the server, another install's
	last, err := store.Uploaded(device)
	if err != nil {
		return err
	}
	if others.Mine != "" && others.Mine != last {
		var own export
		if err := c.call(ctx, "GET", "/api/sync/"+device, nil, &own); err != nil {
			return err // uploading now would lose it
		}
		// No device's name may hold a "+" (web/lib/config.ts).
		if err := own.write(root, earlier); err != nil {
			return err
		}
	}
	if err := store.Sync(root, device); err != nil {
		var skipped wiki.FolderErrors
		if !errors.As(err, &skipped) || skipped[earlier] != nil {
			return err // uploading now would lose what this device's earlier export holds
		}
		for name, e := range skipped {
			failed[name] = e
		}
	}
	mine := filepath.Join(root, device)
	files := map[string]string{}
	err = filepath.WalkDir(mine, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(mine, path)
		if err != nil || !exportFile(rel) {
			return err
		}
		data, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		return err
	}
	var done struct {
		Updated string `json:"updated"`
	}
	if err := c.call(ctx, "PUT", "/api/sync/"+device, map[string]any{"files": files}, &done); err != nil {
		return err
	}
	if err := store.SetUploaded(device, done.Updated); err != nil {
		return err
	}
	if len(failed) > 0 {
		return failed
	}
	return nil
}
