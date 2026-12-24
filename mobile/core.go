// Package mobile is the game's Go engine as Swift sees it on iOS, built
// into an xcframework with gomobile bind. It keeps to types gomobile can
// carry (strings, numbers, errors and these structs); lists cross as JSON.
package mobile

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/bonds"
	campnews "github.com/therealsiege/tuilaoshi/internal/camp"
	"github.com/therealsiege/tuilaoshi/internal/episode"
	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/forge"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/lookup"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/remote"
	"github.com/therealsiege/tuilaoshi/internal/road"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Core is an open wiki and its progress file.
type Core struct {
	store    *wiki.Store
	progress string // the app's own folder: progress, pages, downloaded content

	mu    sync.Mutex
	walk  *road.Walk // the road as last loaded (see road.go); nil: load it
	visit *visit     // what is under way in the town last visited (see town.go)
	event *openEvent // an event or crossing being met (see trail.go)
	plot  *openPlot  // demons overheard plotting
	gate  *road.Gate // the grammar gate being taken (see gate.go)
	line  *road.Line // the scribe's line being written (see chapter.go)

	battle    *fight.Run // the battle being fought (see battle.go)
	forced    bool       // every step onto wild ground meets a soldier (UI tests)
	bossFirst bool       // every stage battle opens on its demon (UI tests)
	demon     *int       // the villager every new mystery's demon is (UI tests, SetRumourDemon); nil: chosen at random
	graded    bool       // signed in: gates end with a typed round Claude grades (SetGrading)
	tests     checks     // the level check and mock test (see assess.go)

	talk        *bonds.Talk               // a conversation with a companion (see party.go)
	talkWaits   *bonds.Talk               // the conversation waiting for Claude's answer
	duelWaits   *bonds.Duel               // the duel waiting for Claude's move (see duel.go)
	duel        *bonds.Duel               // an idiom-chain duel (see duel.go)
	sparsEnded  map[string]bool           // spars saved, left or finished, by sparKey (see spar.go)
	sparsOwed   map[string]*campnews.Duel // ended spars with something not yet saved
	forge       *forge.Round              // a round of the forge (see forge.go)
	forgeWaits  *forge.Round              // the round waiting for Claude's parts
	forgeSample bool                      // the forge works the sample's characters (UI tests)

	forgotten map[string]bool // cards marked unknown in the text being read, by ID (see reading.go)

	hearing *campnews.Hearing // a told chapter's questions being answered (see hearing.go)
	lookup  []lookup.Entry    // the wiki's pages for Look up, indexed once (see lookup.go)
}

// Open opens the wiki in wikiDir (the app bundle's copy, read-only) with
// its progress, and the pages the game writes, kept in progressDir (the
// app's own container).
func Open(wikiDir, progressDir string) (*Core, error) {
	s := wiki.NewStore(wikiDir)
	s.Progress = progressDir
	s.Pages = filepath.Join(progressDir, "pages") // the bundled wiki is read-only
	s.Content = contentDir(progressDir)           // courses downloaded from the server, over the bundle's
	s.Fixed = true                                // pages change only through the store or a download
	s.Course = journey.Course()
	set, err := s.Settings()
	if err != nil {
		return nil, fmt.Errorf("open progress: %w", err)
	}
	s.SetScheduler(set.Scheduler)
	return &Core{store: s, progress: progressDir}, nil
}

// Sync merges in every other device's folder under root (the shared
// iCloud Drive folder), then writes this device's progress to root/name,
// the same format the Mac's TUILAOSHI_SYNC_DIR uses.
func (c *Core) Sync(root, name string) error {
	defer c.reloadRoad() // the merge may move the pilgrim
	return c.store.Sync(root, name)
}

// Export writes the progress as readable files into dir.
func (c *Core) Export(dir string) error { return c.store.Export(dir) }

// Close closes the progress file.
func (c *Core) Close() error { return c.store.Close() }

// Card is a flashcard as the app shows it.
type card struct {
	ID       string   `json:"id"`
	Chinese  string   `json:"chinese"`
	Pinyin   string   `json:"pinyin"`
	English  string   `json:"english"`
	Examples []string `json:"examples,omitempty"`
	Interval int      `json:"interval"`
	Next     string   `json:"next,omitempty"`
	Cloze    string   `json:"cloze,omitempty"` // an example with the word blanked, for sentence mode
	Sentence string   `json:"sentence,omitempty"`
	New      bool     `json:"new,omitempty"`  // a new word, first seen today: show its pinyin
	Kind     string   `json:"kind,omitempty"` // character, vocabulary or grammar (whose Chinese is a pattern)
}

func toCard(c model.Card) card {
	out := card{ID: c.ID, Chinese: c.Chinese, Pinyin: c.Pinyin, English: c.English, Examples: c.Examples, Interval: c.ReviewInterval, New: c.New, Kind: string(c.Type)}
	if !c.NextReview.IsZero() {
		out.Next = wiki.FormatDate(c.NextReview)
	}
	for _, ex := range c.Examples {
		if cloze := wiki.Cloze(ex, c.Chinese); cloze != "" {
			out.Cloze, out.Sentence = cloze, ex
			break
		}
	}
	return out
}

// DueCount is how many cards are due today.
func (c *Core) DueCount() (int, error) {
	due, err := wiki.DueItems(c.store, time.Now())
	return len(due), err
}

// DueCards returns up to limit due cards as a JSON list; a limit below 1
// returns none.
func (c *Core) DueCards(limit int) (string, error) {
	due, err := wiki.DueItems(c.store, time.Now())
	if err != nil {
		return "", err
	}
	n := max(0, min(limit, len(due)))
	out := make([]card, 0, n)
	for _, d := range due[:n] {
		out = append(out, toCard(d))
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// StudyAhead lets ten more new words join today's reviews.
func (c *Core) StudyAhead() error { return c.store.StudyAhead(wiki.StudyAheadStep, time.Now()) }

// Review records an answer to a card (rating 0 again, 1 hard, 2 good,
// 3 easy) and returns the card's new schedule as JSON.
func (c *Core) Review(cardID string, rating int) (string, error) {
	if rating < 0 || rating > 3 {
		return "", fmt.Errorf("rating %d is not 0-3", rating)
	}
	cards, err := c.store.Deck(time.Now()) // a new word starts afresh
	if err != nil {
		return "", err
	}
	for i := range cards {
		if cards[i].ID == cardID {
			if err := c.store.RecordReview(&cards[i], model.DrillDifficulty(rating), time.Now()); err != nil {
				return "", err
			}
			data, err := json.Marshal(toCard(cards[i]))
			return string(data), err
		}
	}
	return "", fmt.Errorf("no card %q", cardID)
}

// answer is one answer in a session, as the app reports it.
type answer struct {
	ID      string `json:"id"`
	Correct bool   `json:"correct"`
	Rating  int    `json:"rating"`
}

// FinishSession records a study session (kind "review" or "drill") from
// its start time (Unix seconds) and its answers as JSON, so the streak,
// the day's stats and copper count it. Each answer's review is already
// saved by Review; this only writes the session. No answers, no session.
func (c *Core) FinishSession(kind string, started int64, answersJSON string) error {
	var answers []answer
	if err := json.Unmarshal([]byte(answersJSON), &answers); err != nil {
		return fmt.Errorf("answers: %w", err)
	}
	if len(answers) == 0 {
		return nil
	}
	if kind != "review" && kind != "drill" {
		return fmt.Errorf("session kind %q is not review or drill", kind)
	}
	sess := model.Session{Type: kind, StartedAt: time.Unix(started, 0), EndedAt: time.Now(), CardsTotal: len(answers)}
	for _, a := range answers {
		if a.Correct {
			sess.CardsCorrect++
		}
		sess.Items = append(sess.Items, model.SessionItem{CardID: a.ID, Correct: a.Correct, Difficulty: model.DrillDifficulty(a.Rating)})
	}
	return c.store.WriteSession(sess)
}

// Today is a few things the journey's embedded content says about today,
// as JSON: the solar term and how many tribulations there are, so the app
// can check the content loaded.
func Today() (string, error) {
	term, starts := journey.TermOn(time.Now())
	data, err := json.Marshal(map[string]any{
		"term": term.Name, "termEnglish": term.English, "termStarts": starts,
		"tribulations": len(journey.AllTribulations()),
	})
	return string(data), err
}

// camp is the numbers camp shows, as the app reads them.
type camp struct {
	Due      int        `json:"due"`
	NewLeft  int        `json:"newLeft"`    // of those due, new words still to learn today
	Waiting  int        `json:"newWaiting"` // new words not yet learned
	Streak   int        `json:"streak"`
	Tongqian int        `json:"tongqian"`
	Yuanbao  int        `json:"yuanbao"`
	Rank     string     `json:"rank"`
	RankEN   string     `json:"rankEnglish"`
	RankN    int        `json:"rankLevel"` // rises with the rank; a mastered word failed can lower it
	Level    int        `json:"level"`
	Bosses   int        `json:"bosses"` // bosses defeated
	Learned  int        `json:"learned"`
	Mastered int        `json:"mastered"`
	Stage    *campStage `json:"stage,omitempty"`
	Party    []string   `json:"party"`
	Term     string     `json:"term"`
	TermEN   string     `json:"termEnglish"`
}

type campStage struct {
	Number   int    `json:"number"`
	Name     string `json:"name"`
	English  string `json:"english"`
	Location string `json:"location"`
	Region   string `json:"region"`
	Demon    string `json:"demon"`
	DemonEN  string `json:"demonEnglish"`
}

// Camp gathers camp's numbers in one call, as JSON: cards due, the streak,
// the purse, rank and level, the stage being worked on, who has joined the
// party, and today's solar term.
func (c *Core) Camp() (string, error) {
	now := time.Now()
	due, err := wiki.DueItems(c.store, now)
	if err != nil {
		return "", err
	}
	today, err := c.store.NewToday(now)
	if err != nil {
		return "", err
	}
	state, err := journey.Calculate(c.store)
	if err != nil {
		return "", err
	}
	purse, err := c.store.Wallet()
	if err != nil {
		return "", err
	}
	cleared, err := c.store.ClearedStages()
	if err != nil {
		return "", err
	}
	term, _ := journey.TermOn(time.Now())
	out := camp{
		Due: len(due), NewLeft: today.Left, Waiting: today.Waiting, Streak: c.store.Streak(now), Tongqian: purse.Tongqian, Yuanbao: purse.Yuanbao,
		Rank: state.Rank.Name, RankEN: state.Rank.English, RankN: state.Rank.Level, Level: state.Level.N,
		Learned: state.Counts.Learned, Mastered: state.Counts.Mastered,
		Party: []string{}, Term: term.Name, TermEN: term.English,
	}
	for _, b := range state.Bosses {
		if b.Defeated {
			out.Bosses++
		}
	}
	for _, p := range journey.Party(cleared) {
		if p.Unlocked {
			out.Party = append(out.Party, p.Name)
		}
	}
	if s := state.Stage; s != nil {
		r := journey.Regions()[journey.RegionOf(s.Number)]
		out.Stage = &campStage{Number: s.Number, Name: s.Name, English: s.English, Location: s.Location,
			Region: r.Name, Demon: s.Opponent.Name, DemonEN: s.Opponent.English}
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// Shadow scores a line said back against the line, character by character,
// as the Mac's shadowing does, and returns the result as JSON.
func Shadow(line, heard string) (string, error) {
	type char struct {
		Char  string `json:"char"`
		Heard bool   `json:"heard"`
	}
	sh := episode.CompareShadow(line, heard)
	out := struct {
		Chars   []char `json:"chars"`
		Percent int    `json:"percent"`
	}{Chars: []char{}, Percent: sh.Percent}
	for _, c := range sh.Chars {
		out.Chars = append(out.Chars, char{string(c.Char), c.Heard})
	}
	data, err := json.Marshal(out)
	return string(data), err
}

// SignInWithApple trades the identity token from Sign in with Apple for
// this device's session with the game's server, as JSON (token, device,
// expiresAt, and claude: whether the account is invited to Claude).
func SignInWithApple(server, identityToken, device string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, err := remote.SignInWithApple(ctx, server, identityToken, device)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(s)
	return string(data), err
}

// SyncWithServer merges the other devices' progress from the game's server
// and uploads this device's.
func (c *Core) SyncWithServer(server, token, device string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	defer c.reloadRoad() // the merge may move the pilgrim
	return remote.Client{Base: server, Token: token}.Sync(ctx, c.store, device)
}

// PairingCode asks the server for a code the Mac claims with -pair.
func PairingCode(server, token string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	code, _, err := remote.Client{Base: server, Token: token}.PairingCode(ctx)
	return code, err
}

// DeleteAccount deletes the account on the game's server, with everything
// it keeps for every device. The progress on this device stays.
func DeleteAccount(server, token string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return remote.Client{Base: server, Token: token}.DeleteAccount(ctx)
}
