package remote

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Ask sends one message to Claude through the server (/api/claude), the
// server's key and daily cap standing in for a key of the device's own,
// and returns the reply's text. The server streams Claude's own events;
// the text deltas are joined, and an error event is an error.
func (c Client) Ask(ctx context.Context, system, message string, maxTokens int) (string, error) {
	body, err := json.Marshal(map[string]any{
		"system":     system,
		"messages":   []map[string]string{{"role": "user", "content": message}},
		"max_tokens": maxTokens,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(c.Base, "/")+"/api/claude", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.http().Do(req)
	if err != nil {
		return "", fmt.Errorf("server: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	if resp.StatusCode >= 300 {
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", fmt.Errorf("server: %w", err)
		}
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			return "", fmt.Errorf("server: %s", e.Error)
		}
		return "", fmt.Errorf("server: %s", resp.Status)
	}
	return readStream(resp.Body)
}

// readStream joins the text of a stream of Claude's events, as
// "event: <type>\ndata: <json>" blocks.
func readStream(r io.Reader) (string, error) {
	var text strings.Builder
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok {
			continue
		}
		var ev struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			return "", fmt.Errorf("server: a reply that isn't Claude's: %w", err)
		}
		switch {
		case ev.Type == "error":
			return "", fmt.Errorf("server: %s", ev.Error.Message)
		case ev.Type == "content_block_delta" && ev.Delta.Type == "text_delta":
			text.WriteString(ev.Delta.Text)
		case ev.Type == "message_stop":
			return text.String(), nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", fmt.Errorf("server: %w", err)
	}
	return "", errors.New("server: Claude's reply was cut off")
}
