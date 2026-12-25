package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/therealsiege/tuilaoshi/internal/journey"
)

func testComposer(t *testing.T) composer {
	t.Helper()
	b, err := loadBible()
	if err != nil {
		t.Fatal(err)
	}
	c, err := journey.LoadContent()
	if err != nil {
		t.Fatal(err)
	}
	return composer{b: b, c: c, direction: b.Direction}
}

func TestEveryCompanionAndBossHasASheet(t *testing.T) {
	p := testComposer(t)
	for _, c := range p.c.Companions {
		if p.b.Characters[c.Name] == "" {
			t.Errorf("companion %s has no character sheet", c.Name)
		}
	}
	for _, b := range p.c.Bosses {
		if p.b.Characters[b.Name] == "" {
			t.Errorf("boss %s has no character sheet", b.Name)
		}
	}
}

func TestEveryTerrainIsDescribed(t *testing.T) {
	p := testComposer(t)
	for _, r := range p.c.Regions {
		if tr := p.b.Terrain[r.Terrain]; tr.Look == "" || tr.Block == "" {
			t.Errorf("region %s: terrain %q has no look or block", r.ID, r.Terrain)
		}
	}
}

// Every subject of every kind composes a whole prompt: framing, subject,
// the world rules, the direction and the never list, with no placeholder
// left unfilled.
func TestEverySubjectComposes(t *testing.T) {
	p := testComposer(t)
	for _, dir := range []string{"real", "clean", "blend"} {
		p.direction = dir
		for kind := range p.b.Kinds {
			names := p.all(kind)
			if len(names) == 0 {
				t.Fatalf("kind %s has no subjects", kind)
			}
			for _, n := range names {
				j, err := p.job(kind, n)
				if err != nil {
					t.Fatalf("%s %s: %v", kind, n, err)
				}
				for _, must := range []string{p.b.World, p.style(), p.b.Never} {
					if !strings.Contains(j.Prompt, strings.TrimSpace(must)) {
						t.Fatalf("%s %s (%s): prompt is missing a block", kind, n, dir)
					}
				}
				if strings.Contains(j.Prompt, "{") || strings.Contains(j.Prompt, "Place: ()") {
					t.Fatalf("%s %s: unfilled placeholder in %q", kind, n, j.Prompt)
				}
				if kind == "map" && j.Layout == nil {
					t.Fatalf("map %s has no layout", n)
				}
			}
		}
	}
}

func TestPortraitsPlaceCharactersWhereTheyAreMet(t *testing.T) {
	p := testComposer(t)
	j, err := p.job("portrait", "白骨精")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(j.Prompt, "White Tiger Ridge") {
		t.Errorf("the White Bone Demon should be painted on White Tiger Ridge:\n%s", j.Prompt)
	}
	if _, err := p.job("portrait", "nobody"); err == nil {
		t.Error("an unknown name should be an error")
	}
}

// Vistas paint only the companions who have joined by the end of the region.
func TestVistasPaintThePartyOfTheTime(t *testing.T) {
	p := testComposer(t)
	early, err := p.job("vista", "liangjie") // stages 8-10: Wukong and the horse, no Pigsy yet
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(early.Prompt, "golden monkey") || strings.Contains(early.Prompt, "pig-faced") {
		t.Errorf("Mountain of Two Frontiers should show Wukong but not Pigsy:\n%s", early.Prompt)
	}
	late, err := p.job("vista", "baihu")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(late.Prompt, "blue-faced") {
		t.Errorf("White Tiger Ridge should show all the pilgrims:\n%s", late.Prompt)
	}
}

// Every scene plays at a real tribulation, and everyone in it has a sheet,
// so their design is fixed before they are painted in a fight.
func TestEveryScenePlaysAtAStageWithItsCastDrawn(t *testing.T) {
	p := testComposer(t)
	if len(p.b.Scenes) == 0 {
		t.Fatal("bible.yaml has no scenes")
	}
	stages := map[int]bool{}
	for _, tr := range p.c.Tribulations {
		stages[tr.Number] = true
	}
	ids := map[string]bool{}
	for _, s := range p.b.Scenes {
		if s.ID == "" || ids[s.ID] || strings.ContainsAny(s.ID, "/ ") {
			t.Errorf("scene %q: ids must be unique and safe as file names", s.ID)
		}
		ids[s.ID] = true
		if !stages[s.Stage] {
			t.Errorf("scene %s: no tribulation %d", s.ID, s.Stage)
		}
		if len(s.Cast) == 0 || strings.TrimSpace(s.Text) == "" {
			t.Errorf("scene %s: needs a cast and a description", s.ID)
		}
		for _, n := range s.Cast {
			if p.b.Characters[n] == "" {
				t.Errorf("scene %s: %s has no character sheet", s.ID, n)
			}
		}
		if s.Frame != "" && p.b.SceneFrames[s.Frame] == "" {
			t.Errorf("scene %s: no scene frame %q", s.ID, s.Frame)
		}
		if s.Frame == "move" && len(s.Cast) != 1 {
			t.Errorf("scene %s: a battle move shows one character alone, not %v", s.ID, s.Cast)
		}
	}
}

// A scene that names a frame is framed by it instead of as a battle, and
// one that names no such frame is an error.
func TestScenesPickTheirFrame(t *testing.T) {
	p := testComposer(t)
	battle := strings.TrimSpace(p.b.Kinds["scene"].Frame)
	for id, frame := range map[string]string{"tang-strike": "move", "buddha-entrance": "story", "tiger-entrance": "entrance"} {
		j, err := p.job("scene", id)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(j.Prompt, strings.TrimSpace(p.b.SceneFrames[frame])) || strings.Contains(j.Prompt, battle) {
			t.Errorf("%s should be framed as %s, not as a battle", id, frame)
		}
	}
	p.b.Scenes = append(p.b.Scenes, Scene{ID: "odd", Stage: 20, Frame: "nope", Cast: []string{"唐僧"}, Text: "x"})
	if _, err := p.job("scene", "odd"); err == nil {
		t.Error("a scene with an unknown frame should be an error")
	}
}

// A scene's prompt carries its framing, story, cast sheets and place, and
// keeps every one of its cast to their approved picture.
func TestScenesComposeFromTheNovel(t *testing.T) {
	p := testComposer(t)
	j, err := p.job("scene", "baigu-strike")
	if err != nil {
		t.Fatal(err)
	}
	if j.Ratio != "16:9" {
		t.Errorf("scenes are 16:9, got %s", j.Ratio)
	}
	for _, must := range []string{p.b.Kinds["scene"].Frame, "skeleton", "White Tiger Ridge", "Tang Sanzang, the monk", "focal clash"} {
		if !strings.Contains(j.Prompt, strings.TrimSpace(must)) {
			t.Errorf("baigu-strike prompt is missing %q", must)
		}
	}
	want := []figure{{"孙悟空", "Sun Wukong"}, {"白骨精", "White Bone Demon"}, {"唐僧", "Tang Sanzang"}}
	if len(j.Keep) != len(want) {
		t.Fatalf("keep %v, want %v", j.Keep, want)
	}
	for i := range want {
		if j.Keep[i] != want[i] {
			t.Errorf("keep[%d] = %v, want %v", i, j.Keep[i], want[i])
		}
	}
	// A backstory names its own place instead of the stage's region.
	e, err := p.job("scene", "erlang-havoc")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(e.Prompt, "Place: Flower-Fruit Mountain") || strings.Contains(e.Prompt, "Mountain of Two Frontiers") {
		t.Errorf("erlang-havoc should be on Flower-Fruit Mountain:\n%s", e.Prompt)
	}
	if _, err := p.job("scene", "nowhere"); err == nil {
		t.Error("an unknown scene should be an error")
	}
	p.b.Scenes = append(p.b.Scenes, Scene{ID: "stranger", Stage: 20, Cast: []string{"nobody"}, Text: "x"})
	if _, err := p.job("scene", "stranger"); err == nil {
		t.Error("a scene with someone who has no sheet should be an error")
	}
}

// A tall scene fills the phone's screen: 9:16, its own framing and the
// tall one, and a cast named in English though no game content lists them.
func TestTallScenesFillThePhone(t *testing.T) {
	p := testComposer(t)
	j, err := p.job("scene", "mother-shields")
	if err != nil {
		t.Fatal(err)
	}
	if j.Ratio != "9:16" {
		t.Errorf("a tall scene is 9:16, got %s", j.Ratio)
	}
	if !strings.Contains(j.Prompt, strings.TrimSpace(p.b.SceneFrames["tall"])) || !strings.Contains(j.Prompt, "a tall cinematic") || strings.Contains(j.Prompt, "a wide cinematic") {
		t.Errorf("mother-shields should be framed as a tall picture:\n%s", j.Prompt)
	}
	if want := (figure{"殷温娇", "Yin Wenjiao"}); len(j.Keep) != 2 || j.Keep[0] != want {
		t.Errorf("keep %v, want %v first", j.Keep, want)
	}
}

// Every full-screen chapter scene is in the iPhone app's catalogue, and so
// is everyone in it: as one of the chapters' people, or as a foe's portrait.
func TestTallScenesAreInTheApp(t *testing.T) {
	const catalog = "../../ios/App/Assets.xcassets"
	has := func(set string) bool {
		pics, err := filepath.Glob(filepath.Join(catalog, set+".imageset", "*.jpg"))
		if err != nil {
			t.Fatal(err)
		}
		_, err = os.Stat(filepath.Join(catalog, set+".imageset", "Contents.json"))
		return err == nil && len(pics) == 1
	}
	for _, s := range testComposer(t).b.Scenes {
		if !s.Tall {
			continue
		}
		if !has("Chapters/chapter-" + s.ID) {
			t.Errorf("no Chapters/chapter-%s.imageset", s.ID)
		}
		for _, n := range s.Cast {
			if !has("Chapters/cast-"+n) && !has("Portraits/portrait-"+n) {
				t.Errorf("scene %s: no picture of %s in the app", s.ID, n)
			}
		}
	}
}
