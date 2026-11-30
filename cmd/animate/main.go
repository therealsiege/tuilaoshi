// Command animate turns approved cut-scene stills into 10-second clips with
// Higgsfield's Seedance 2.5 image-to-video. It costs credits: ask Clint
// before running it without -dry-run.
//
//	animate -dry-run                    say what it would do, spend nothing
//	animate -only baigu-strike,redboy-fire
//	animate -upload-only                upload the stills, print their URLs
//
// For each finished still in ART/scene that passed ART/scene/AUDIT.md and
// has no ART/video/NAME-seedance10.mp4 yet, six at a time: the still is
// shrunk to a JPEG and uploaded to the public Vercel Blob store under a
// random cut-XXXX/ folder; the clip is asked for with the still's URL and
// a prompt made of the "Scene:" line of NAME.txt and a style suffix that
// keeps faces, costumes and weapons; when it is done it is saved as
// NAME-seedance10.mp4. On "credit balance is too low" no more clips are
// started, the running ones finish, and it says which were left undone.
//
// HIGGSFIELD_API_ID and HIGGSFIELD_API_KEY come from ~/.config/tuilaoshi/env
// (or the file it names in TUILAOSHI_ART_ENV). The Blob token is pulled at
// run time with `vercel env pull` from the linked web/ project into a
// temporary file that is deleted at once. No key is ever printed.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// style is added to every prompt so the clip stays on model.
const style = " Animate this exact picture: keep the clean painted cel-shaded illustration style, the same faces," +
	" costumes, weapons and colours as shown. Smooth, dramatic motion; the camera moves gently. No text, no letters."

const suffix = "-seedance10.mp4"

var sceneLine = regexp.MustCompile(`(?m)^Scene:\s*(.+)$`)

// prompt is the still's "Scene:" line from NAME.txt plus the style suffix.
func prompt(txtPath string) (string, error) {
	data, err := os.ReadFile(txtPath)
	if err != nil {
		return "", err
	}
	m := sceneLine.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("%s has no Scene: line", txtPath)
	}
	return strings.TrimSpace(string(m[1])) + style, nil
}

// plan is what a run will do: the stills to animate, and every other still
// with the reason it is left.
type plan struct {
	todo    []string
	skipped []string // "NAME: reason"
}

// makePlan picks the stills in art/scene to animate: finished, ok in
// AUDIT.md, in only (when given) and without a clip in art/video.
func makePlan(art string, only []string) (plan, error) {
	sceneDir := filepath.Join(art, "scene")
	names, err := stills(sceneDir)
	if err != nil {
		return plan{}, err
	}
	ok, err := verdicts(filepath.Join(sceneDir, "AUDIT.md"), names)
	if err != nil {
		return plan{}, err
	}
	want := map[string]bool{}
	for _, n := range only {
		want[n] = true
	}
	var p plan
	found := map[string]bool{}
	for _, n := range names {
		if len(want) > 0 && !want[n] {
			continue
		}
		found[n] = true
		passed, audited := ok[n]
		switch {
		case !audited:
			p.skipped = append(p.skipped, n+": not in AUDIT.md (audit it first)")
		case !passed:
			p.skipped = append(p.skipped, n+": still off in AUDIT.md")
		case exists(filepath.Join(art, "video", n+suffix)):
			p.skipped = append(p.skipped, n+": kept (video/"+n+suffix+" exists)")
		default:
			p.todo = append(p.todo, n)
		}
	}
	for n := range want {
		if found[n] {
			continue
		}
		return plan{}, fmt.Errorf("no finished still %s in %s", n, sceneDir)
	}
	return p, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// runner animates a plan's stills.
type runner struct {
	art     string
	folder  string // the blob folder, cut-XXXX
	r       remote
	jobs    int
	seconds int
	out     io.Writer
}

// run animates every name, jobs at a time, and returns how many failed and
// the names left undone because the credit ran out.
func (rn runner) run(names []string) (failed int, unstarted []string) {
	var (
		mu     sync.Mutex
		broke  atomic.Bool
		wg     sync.WaitGroup
		queue  = make(chan string)
		report = func(format string, a ...any) {
			mu.Lock()
			defer mu.Unlock()
			fmt.Fprintf(rn.out, format+"\n", a...) //nolint:errcheck // progress lines
		}
	)
	for i := 0; i < rn.jobs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range queue {
				if broke.Load() {
					mu.Lock()
					unstarted = append(unstarted, n)
					mu.Unlock()
					continue
				}
				err := rn.one(n)
				switch {
				case errors.Is(err, errCredits):
					broke.Store(true)
					mu.Lock()
					unstarted = append(unstarted, n)
					mu.Unlock()
					report("%s: %v; no more clips will be started", n, err)
				case err != nil:
					mu.Lock()
					failed++
					mu.Unlock()
					report("%s: %v", n, err)
				default:
					report("%s: saved video/%s%s", n, n, suffix)
				}
			}
		}()
	}
	for _, n := range names {
		queue <- n
	}
	close(queue)
	wg.Wait()
	return failed, unstarted
}

// one uploads a still, asks for its clip and saves it.
func (rn runner) one(name string) error {
	p, err := prompt(filepath.Join(rn.art, "scene", name+".txt"))
	if err != nil {
		return err
	}
	data, err := jpegOf(filepath.Join(rn.art, "scene", name+".png"), 1920)
	if err != nil {
		return err
	}
	imageURL, err := rn.r.upload(rn.folder+"/"+name+".jpg", data)
	if err != nil {
		return err
	}
	clip, err := rn.r.animate(imageURL, p, rn.seconds)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(rn.art, "video"), 0o755); err != nil {
		return err
	}
	return rn.r.download(clip, filepath.Join(rn.art, "video", name+suffix))
}

func main() {
	home, err := os.UserHomeDir()
	check(err)
	art := flag.String("art", filepath.Join(home, "TuiLaoShi art", "clean"), "the clean art folder (scene/ in, video/ out)")
	only := flag.String("only", "", "comma-separated still names (default: every approved still)")
	dry := flag.Bool("dry-run", false, "print what would be done; upload and spend nothing")
	uploadOnly := flag.Bool("upload-only", false, "upload the stills and print their URLs; ask for no clips")
	jobs := flag.Int("jobs", 6, "clips at a time")
	seconds := flag.Int("duration", 10, "clip length in seconds")
	model := flag.String("model", "bytedance/seedance-2.5/image-to-video", "Higgsfield model path")
	vercelDir := flag.String("vercel-dir", "", "the Vercel-linked folder holding the Blob token (default: web/ of the main checkout)")
	flag.Parse()

	var names []string
	if *only != "" {
		for _, n := range strings.Split(*only, ",") {
			names = append(names, strings.TrimSpace(n))
		}
	}
	p, err := makePlan(*art, names)
	check(err)
	for _, s := range p.skipped {
		fmt.Println(s)
	}
	folder := "cut-" + nonce()
	if *dry {
		for _, n := range p.todo {
			pr, err := prompt(filepath.Join(*art, "scene", n+".txt"))
			check(err)
			fmt.Printf("%s: would upload scene/%s.png as %s/%s.jpg, ask %s for %d s, save video/%s%s\n  prompt: %s\n",
				n, n, folder, n, *model, *seconds, n, suffix, pr)
		}
		fmt.Printf("dry run: %d to animate, %d left; nothing uploaded or spent\n", len(p.todo), len(p.skipped))
		return
	}
	if len(p.todo) == 0 {
		fmt.Println("nothing to animate")
		return
	}
	if *vercelDir == "" {
		*vercelDir = defaultVercelDir()
	}
	token, err := blobToken(*vercelDir)
	check(err)
	r := remote{
		client: &http.Client{Timeout: 5 * time.Minute}, blobAPI: "https://vercel.com/api/blob", blobToken: token,
		api: "https://platform.higgsfield.ai", model: *model, poll: 15 * time.Second, timeout: 40 * time.Minute,
	}
	if *uploadOnly {
		for _, n := range p.todo {
			data, err := jpegOf(filepath.Join(*art, "scene", n+".png"), 1920)
			check(err)
			u, err := r.upload(folder+"/"+n+".jpg", data)
			check(err)
			fmt.Println(n, u)
		}
		return
	}
	r.auth, err = higgsfieldAuth(home)
	check(err)
	rn := runner{art: *art, folder: folder, r: r, jobs: max(1, *jobs), seconds: *seconds, out: os.Stdout}
	failed, unstarted := rn.run(p.todo)
	if len(unstarted) > 0 {
		fmt.Printf("credit ran out: top up Higgsfield, then run again for: %s\n", strings.Join(unstarted, ","))
	}
	fmt.Printf("%d to animate: %d failed, %d not done for want of credit\n", len(p.todo), failed, len(unstarted))
	if failed > 0 || len(unstarted) > 0 {
		os.Exit(1)
	}
}

// higgsfieldAuth reads the Higgsfield key pair from the game's settings
// file, or the file it names in TUILAOSHI_ART_ENV.
func higgsfieldAuth(home string) (string, error) {
	settings := filepath.Join(home, ".config", "tuilaoshi", "env")
	files := []string{settings}
	if s, err := readKeys(settings, "TUILAOSHI_ART_ENV"); err == nil && s["TUILAOSHI_ART_ENV"] != "" {
		files = append(files, s["TUILAOSHI_ART_ENV"])
	}
	for _, f := range files {
		k, err := readKeys(f, "HIGGSFIELD_API_ID", "HIGGSFIELD_API_KEY")
		if err == nil && k["HIGGSFIELD_API_ID"] != "" && k["HIGGSFIELD_API_KEY"] != "" {
			return "Key " + k["HIGGSFIELD_API_ID"] + ":" + k["HIGGSFIELD_API_KEY"], nil
		}
	}
	return "", fmt.Errorf("no HIGGSFIELD_API_ID and HIGGSFIELD_API_KEY in %s", strings.Join(files, " or "))
}

// defaultVercelDir is web/ in the main checkout (worktrees have no
// .vercel link of their own), else web/ here.
func defaultVercelDir() string {
	out, err := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err == nil {
		return filepath.Join(filepath.Dir(strings.TrimSpace(string(out))), "web")
	}
	return "web"
}

func nonce() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "animate:", err)
		os.Exit(1)
	}
}
