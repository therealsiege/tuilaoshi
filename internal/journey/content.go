package journey

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// The journey's story content lives in content/*.yaml, embedded in the
// binary. Adding a demon, boss, lore passage or line of dialogue is a data
// change; content_test.go validates the whole set.
//
//go:embed content/*.yaml
var contentFS embed.FS

// Content is the journey's story data.
type Content struct {
	Tribulations []Tribulation
	Bestiary     []BestiaryEntry
	Bosses       []Boss
	Companions   []Companion
	Lore         []LoreEntry
	Dialogue     []Dialogue
	Themes       []Theme
	Progression  Progression
	Story        storyBook
	Episodes     episodeBook
	Soldiers     []Soldier
	Gear         []Gear
	Bonds        []Bond
	Towns        []Town
	Spirits      []Spirit
	Regions      []Region
	Materials    []Material
	Festivals    []Festival
	Events       []Event
	Crossings    []Crossing
	Alms         []Alms
	Riddles      []Riddle
	SolarTerms   []SolarTerm
	Gates        []Gate
	Plots        []Plot
	Mysteries    []Mystery
	Errands      []Errand
	Baigu        Baigu
	GrammarGates []GrammarGate
	Chapters     []Chapter
}

// Progression sets which characters count toward opening a stage.
type Progression struct {
	LearningUntil    int     `yaml:"learning_until"`    // last stage that counts characters being learned
	LearningInterval int     `yaml:"learning_interval"` // review interval (days) that counts as learned
	EpisodeStep      float64 `yaml:"episode_step"`      // tribulations between the learner's episodes
	ChapterShare     int     `yaml:"chapter_share"`     // percent of a chapter's words learned that opens the next
}

// LearnedInterval is the review interval, in days, at which a character or
// word counts as learned.
func LearnedInterval() int { return content.Progression.LearningInterval }

// EpisodeStage is the tribulation at which the learner's episode n opens.
func EpisodeStage(n int) int {
	return min(1+int(float64(max(n-1, 0))*content.Progression.EpisodeStep), len(content.Tribulations))
}

// content is loaded once at startup; the embedded files are checked by
// tests, so a parse failure is a build defect.
var content = mustLoadContent()

func mustLoadContent() Content {
	c, err := LoadContent()
	if err != nil {
		panic(err)
	}
	return c
}

// contentFiles names each content file (content/NAME.yaml) and the part
// of c it is read into.
func contentFiles(c *Content) []struct {
	name string
	into any
} {
	return []struct {
		name string
		into any
	}{
		{"tribulations", &c.Tribulations},
		{"bestiary", &c.Bestiary},
		{"bosses", &c.Bosses},
		{"companions", &c.Companions},
		{"lore", &c.Lore},
		{"dialogue", &c.Dialogue},
		{"themes", &c.Themes},
		{"progression", &c.Progression},
		{"scenes", &c.Story},
		{"episodes", &c.Episodes},
		{"soldiers", &c.Soldiers},
		{"gear", &c.Gear},
		{"bonds", &c.Bonds},
		{"towns", &c.Towns},
		{"spirits", &c.Spirits},
		{"regions", &c.Regions},
		{"materials", &c.Materials},
		{"festivals", &c.Festivals},
		{"events", &c.Events},
		{"crossings", &c.Crossings},
		{"alms", &c.Alms},
		{"riddles", &c.Riddles},
		{"solarterms", &c.SolarTerms},
		{"passport", &c.Gates},
		{"plots", &c.Plots},
		{"mysteries", &c.Mysteries},
		{"errands", &c.Errands},
		{"baigu", &c.Baigu},
		{"grammar_gates", &c.GrammarGates},
		{"chapters", &c.Chapters},
	}
}

// ContentFileNames are the content files the game loads, without .yaml.
func ContentFileNames() []string {
	var names []string
	for _, f := range contentFiles(&Content{}) {
		names = append(names, f.name)
	}
	return names
}

// DecodeContentFile reads one content file as the game does, but strictly:
// a key the game has no field for (a typo, a misplaced field) is an error.
func DecodeContentFile(name string, data []byte) error {
	for _, f := range contentFiles(&Content{}) {
		if f.name == name {
			dec := yaml.NewDecoder(bytes.NewReader(data))
			dec.KnownFields(true)
			if err := dec.Decode(f.into); err != nil && !errors.Is(err, io.EOF) {
				return fmt.Errorf("%s.yaml: %w", name, err)
			}
			return nil
		}
	}
	return fmt.Errorf("%s.yaml: not a file the game loads", name)
}

// LoadContent parses the embedded content files.
func LoadContent() (Content, error) {
	var c Content
	for _, f := range contentFiles(&c) {
		data, err := contentFS.ReadFile("content/" + f.name + ".yaml")
		if err != nil {
			return Content{}, fmt.Errorf("journey content: %w", err)
		}
		if err := yaml.Unmarshal(data, f.into); err != nil {
			return Content{}, fmt.Errorf("journey content %s.yaml: %w", f.name, err)
		}
	}
	for i := range c.Bestiary {
		c.Bestiary[i].Art, c.Bestiary[i].ArtLines = strings.Join(c.Bestiary[i].ArtLines, "\n"), nil
		if c.Bestiary[i].ImagePath == "" {
			c.Bestiary[i].ImagePath = fmt.Sprintf("assets/images/demons/%s.png", c.Bestiary[i].Name)
		}
	}
	for i := range c.Soldiers {
		s := &c.Soldiers[i]
		s.Art, s.ArtLines = strings.Join(s.ArtLines, "\n"), nil
		if s.Art == "" {
			s.Art = rankArt[s.Rank]
		}
		if s.ImagePath == "" {
			s.ImagePath = fmt.Sprintf("assets/images/soldiers/%s.png", s.Name)
		}
	}
	loadSpirits(&c)
	return c, nil
}
