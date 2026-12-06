package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // the stills are PNG
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/image/draw"
)

// errCredits is Higgsfield saying the account cannot pay for a clip.
var errCredits = errors.New("credit balance is too low")

// lowCredit reports whether a Higgsfield message is the out-of-credit one.
func lowCredit(msg string) bool {
	return strings.Contains(strings.ToLower(msg), "credit balance is too low")
}

// jpegOf decodes a still and re-encodes it as a JPEG at most maxPx on its
// longest side, small enough to upload and for the model to fetch.
func jpegOf(path string, maxPx int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > maxPx || h > maxPx {
		if w >= h {
			w, h = maxPx, h*maxPx/w
		} else {
			w, h = w*maxPx/h, maxPx
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90})
	return buf.Bytes(), err
}

// blobToken pulls the Vercel project's env into a private temporary file,
// reads BLOB_READ_WRITE_TOKEN from it and deletes the file at once. The
// token is never printed.
func blobToken(vercelDir string) (string, error) {
	dir, err := os.MkdirTemp("", "animate-env-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // removed and checked below; this is for early returns
	file := filepath.Join(dir, "env")
	cmd := exec.Command("vercel", "env", "pull", file, "--yes", "--cwd", vercelDir)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("vercel env pull in %s: %v: %s", vercelDir, err, lastLine(stderr.String()))
	}
	keys, err := readKeys(file, "BLOB_READ_WRITE_TOKEN")
	if rerr := os.RemoveAll(dir); rerr != nil {
		return "", fmt.Errorf("delete the pulled env file %s at once: %w", file, rerr)
	}
	if err != nil {
		return "", err
	}
	if keys["BLOB_READ_WRITE_TOKEN"] == "" {
		return "", fmt.Errorf("no BLOB_READ_WRITE_TOKEN in the env of the Vercel project at %s", vercelDir)
	}
	return keys["BLOB_READ_WRITE_TOKEN"], nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}

// readKeys reads the named keys from a KEY=VALUE env file, quotes and
// "export " allowed.
func readKeys(path string, names ...string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimPrefix(strings.TrimSpace(line), "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok || !want[strings.TrimSpace(k)] {
			continue
		}
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return out, nil
}

// remote talks to the Vercel Blob store and Higgsfield.
type remote struct {
	client    *http.Client
	blobAPI   string // https://vercel.com/api/blob
	blobToken string
	api       string // https://platform.higgsfield.ai
	auth      string // "Key ID:SECRET"
	model     string // bytedance/seedance-2.5/image-to-video
	poll      time.Duration
	timeout   time.Duration
}

// upload puts data in the public blob store at pathname, overwriting, and
// returns its public URL.
func (r remote) upload(pathname string, data []byte) (string, error) {
	req, err := http.NewRequest(http.MethodPut, r.blobAPI+"/?pathname="+url.QueryEscape(pathname), bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+r.blobToken)
	req.Header.Set("x-api-version", "12") // as the vercel CLI's @vercel/blob sends
	req.Header.Set("x-vercel-blob-access", "public")
	req.Header.Set("x-content-type", "image/jpeg")
	req.Header.Set("x-add-random-suffix", "0")
	req.Header.Set("x-allow-overwrite", "1")
	var out struct {
		URL string `json:"url"`
	}
	if err := r.do(req, &out); err != nil {
		return "", fmt.Errorf("blob upload of %s: %w", pathname, err)
	}
	if out.URL == "" {
		return "", fmt.Errorf("blob upload of %s: no url in the reply", pathname)
	}
	return out.URL, nil
}

// status is a Higgsfield request's state.
type status struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Video  struct {
		URL string `json:"url"`
	} `json:"video"`
}

// animate asks for one clip of imageURL and waits for it; it returns the
// clip's URL. errCredits means the account is out of credit.
func (r remote) animate(imageURL, prompt string, seconds int) (string, error) {
	body, err := json.Marshal(map[string]any{"image_url": imageURL, "prompt": prompt, "duration": seconds})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, r.api+"/"+r.model, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", r.auth)
	req.Header.Set("Content-Type", "application/json")
	var sub struct {
		RequestID string `json:"request_id"`
	}
	if err := r.do(req, &sub); err != nil {
		if lowCredit(err.Error()) {
			return "", errCredits
		}
		return "", fmt.Errorf("refused: %w", err)
	}
	if sub.RequestID == "" {
		return "", fmt.Errorf("no request_id in the reply")
	}
	deadline := time.Now().Add(r.timeout)
	for time.Now().Before(deadline) {
		time.Sleep(r.poll)
		req, err := http.NewRequest(http.MethodGet, r.api+"/requests/"+sub.RequestID+"/status", nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", r.auth)
		var s status
		if err := r.do(req, &s); err != nil {
			continue // a dropped poll; ask again
		}
		switch s.Status {
		case "completed":
			if s.Video.URL == "" {
				return "", fmt.Errorf("completed with no video url")
			}
			return s.Video.URL, nil
		case "failed", "nsfw", "canceled":
			if lowCredit(s.Error) {
				return "", errCredits
			}
			return "", fmt.Errorf("%s: %s", s.Status, s.Error)
		}
	}
	return "", fmt.Errorf("not done after %s (request %s)", r.timeout, sub.RequestID)
}

// download saves url to path, through a .part file so a broken download
// never looks like a finished clip.
func (r remote) download(url, path string) error {
	resp, err := r.client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", resp.Status)
	}
	part := path + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		return errors.Join(err, f.Close(), os.Remove(part))
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(part, path)
}

// do sends req and decodes a JSON reply into out; a non-2xx reply is an
// error carrying the start of its body.
func (r remote) do(req *http.Request, out any) error {
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode/100 != 2 {
		if len(data) > 300 {
			data = data[:300]
		}
		return fmt.Errorf("%s: %s", resp.Status, data)
	}
	return json.Unmarshal(data, out)
}
