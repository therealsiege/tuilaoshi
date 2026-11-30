package main

import (
	"fmt"
	"strings"

	"github.com/therealsiege/tuilaoshi/internal/claude"
)

const proofSystem = `You proofread a Chinese textbook read by OCR against a speech transcript of its recording. Each item is "scan|heard|n|A|B": the line as the scan reads it, what speech recognition heard for it, and that its n-th Chinese character reads A in the scan but B in the transcript. The scan is usually right; speech recognition often writes a wrong character of the same or a similar sound. Answer "B" only when B is clearly the textbook's character and A a misreading of the print (the two look alike, and only B makes sense in the sentence); otherwise "A". Reply with only a JSON array of "A" or "B", one per item, in order.`

// claudeProof has Claude judge each flagged character (with -claude;
// it uses the API key the translation step uses) and corrects those it
// takes to be the scan's misreadings. It reports how many.
func claudeProof(items []*proofLineItem) (int, error) {
	type ask struct {
		it *proofLineItem
		f  finding
	}
	var todo []ask
	var prompts []string
	for _, it := range items {
		for _, f := range it.findings {
			if f.Kind == flagged {
				todo = append(todo, ask{it, f})
				prompts = append(prompts, fmt.Sprintf("%s|%s|%d|%c|%c", string(it.han), string(it.heard), f.At+1, f.OCR, f.Heard))
			}
		}
	}
	if len(todo) == 0 {
		return 0, nil
	}
	loadKey()
	client := claude.New()
	if !client.Ready() {
		return 0, fmt.Errorf("%d flagged characters to judge: %s", len(todo), claude.NeedsKey)
	}
	done := 0
	for start := 0; start < len(todo); start += 15 {
		end := min(start+15, len(todo))
		got, ok := askJSON(client, proofSystem, prompts[start:end])
		if !ok {
			continue // left flagged
		}
		for i, a := range todo[start:end] {
			if strings.TrimSpace(got[i]) == "B" && a.it.fixedHan[a.f.At] == a.f.OCR {
				a.it.fixedHan[a.f.At] = a.f.Heard
				done++
			}
		}
	}
	return done, nil
}
