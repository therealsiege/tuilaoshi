package fight

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/road"
	"github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// Run is a whole battle as the phone plays it, by the Mac's rules: on the
// road, a soldier met on wild ground, or the open stage's soldiers and
// then its demon, the wounds carried in and out; at camp, the Inner Demon
// or a nightmare (rematch.go). Questions are answered by how well the word
// is known (rpg.ModeFor), and a stage's boss falls in two phases
// (phases.go). The White Bone Demon's tribulation is her three disguises
// instead (Baigu). Each answer readies the next question, or ends the
// battle with its Result.
type Run struct {
	Store     *wiki.Store
	Battle    *rpg.Battle
	For       For
	Gauntlet  []journey.Soldier // a stage's soldiers, before its demon
	Foe       int               // the fight under way: len(Gauntlet) is the demon
	Abilities []string          // the abilities in play, as the intro says them
	Phase     string            // a boss's: PhaseVocabulary or PhaseGrammar; "" for others
	Gate      *road.Gate        // the grammar phase's sentence
	Baigu     *Baigu            // the White Bone Demon's disguises, fought in place of a battle
	Last      *Turn             // what came of the last answer
	Result    *Result           // set once the battle is over

	cards      []model.Card
	mastered   int
	radicals   map[string]string
	difficulty rpg.Difficulty
	pct        int
	rng        *rand.Rand
	session    model.Session
	reviewed   Reviewed
	saved      bool
	err        error // the last error saving an answer

	Asked int // questions asked so far: one word may be asked twice running
}

// Turn is what came of an answer.
type Turn struct {
	Correct bool
	Damage  int    // dealt, or taken
	Answer  string // what was chosen or typed
	Right   string // the right answer
	Event   string // what an ability did, or the gate's note
	Chinese string // the word or sentence asked
	Pinyin  string
	English string
	Hints   []string
}

// Result is how a battle ended.
type Result struct {
	Won      bool
	XP       int
	Accuracy int
	MaxCombo int
	Paid     Paid
	Cleared  int                 // the stage cleared, if this won it
	Joined   []journey.Companion // who joins the party for clearing it
	Next     string              // the stage's next foe, when a soldier falls
	Fell     bool                // lost: carried back to the last town
	Err      error               // why it couldn't all be saved
}

var (
	errOver    = errors.New("the battle is over")
	errNotOver = errors.New("the battle is still being fought")
)

// load reads what a road battle needs: the words of the stage being
// worked on (the weakest of them when it is an open boss stage, as on the
// Mac), the party, and the difficulty for setting.
func load(store *wiki.Store, setting string, rng *rand.Rand) (*Run, *journey.Stage, error) {
	cards, cardsErr := store.DrillableCards()
	pool, poolErr := store.StudyPool(time.Now(), journey.MinStageWords) // studied and today's new words
	pages, pagesErr := store.ListPages()
	cleared, clearedErr := store.ClearedStages()
	if err := errors.Join(cardsErr, poolErr, pagesErr, clearedErr); err != nil {
		return nil, nil, err
	}
	counts := journey.CountProgress(pages)
	next := journey.CurrentStage(journey.Stages(counts, cleared))
	r := &Run{Store: store, cards: pool, mastered: counts.LevelPoints(), radicals: journey.RadicalIndex(pages), rng: rng}
	r.For = For{Road: true, LastFoe: true, Cleared: cleared}
	if next != nil {
		r.cards, _ = Words(store, *next, pages, pool, cards)
		if next.Status == journey.StageOpen && next.Boss != nil {
			r.cards = rpg.WeakCards(r.cards)
		}
	}
	r.difficulty, r.pct = Difficulty(store, setting)
	return r, next, nil
}

// Encounter readies a fight with soldier s, met on wild ground, quizzing
// the coming stage's words. setting is the learner's difficulty.
func Encounter(store *wiki.Store, s journey.Soldier, setting string, rng *rand.Rand) (*Run, error) {
	r, _, err := load(store, setting, rng)
	if err != nil {
		return nil, err
	}
	r.Battle = rpg.NewSoldierBattle(r.cards, s, r.mastered)
	return r, r.begin()
}

// Stage readies the open stage's battle: its soldiers, then its demon.
func Stage(store *wiki.Store, setting string, rng *rand.Rand) (*Run, error) {
	r, next, err := load(store, setting, rng)
	if err != nil {
		return nil, err
	}
	if next == nil || next.Status != journey.StageOpen {
		return nil, errors.New("no tribulation is open to fight")
	}
	r.For.Stage = next
	if BaiguFight(next) {
		return r, r.beginBaigu()
	}
	r.Gauntlet = Gauntlet(next.Number, r.difficulty, rng)
	r.For.LastFoe = len(r.Gauntlet) == 0
	r.Battle = StageBattle(r.cards, *next, r.Gauntlet, 0, r.mastered)
	return r, r.begin()
}

// begin puts the abilities in play and the wounds on, and asks the first
// question.
func (r *Run) begin() error {
	b := r.Battle
	b.Difficulty = r.difficulty
	lines, err := Abilities(r.Store, b, r.For.Cleared, r.difficulty, r.pct, "")
	r.Abilities = lines
	b.Radicals = r.radicals
	if r.For.Road {
		err = last(err, ApplyWounds(r.Store, b))
	}
	r.session = model.Session{StartedAt: time.Now(), Type: "battle"}
	r.reviewed, r.saved, r.Last, r.Result, r.Gate = Reviewed{}, false, nil, nil, nil
	r.Phase = ""
	if r.phased() {
		r.Phase = PhaseVocabulary
	}
	b.State = rpg.BattlePlayerTurn
	r.ask()
	if b.Question == nil {
		return errors.New("there are no words to fight with yet: study a few first")
	}
	return err
}

// Boss reports whether this fight is against a boss: a stage's, the
// Inner Demon, or a nightmare.
func (r *Run) Boss() bool {
	return r.For.LastFoe && (r.For.Stage != nil && r.For.Stage.Boss != nil || r.For.Inner || r.For.Nightmare != "")
}

// ask readies the next question.
func (r *Run) ask() {
	b := r.Battle
	r.Asked++
	b.Selected = 0
	if r.Phase == PhaseGrammar {
		b.Question = r.grammarQuestion()
		return
	}
	b.Question = b.Ask(r.cards, r.Boss())
}

// question is the question being answered, if the battle is under way.
func (r *Run) question(modes ...string) (*rpg.CombatQuestion, error) {
	q := r.Battle.Question
	switch {
	case r.Result != nil:
		return nil, errOver
	case q == nil:
		return nil, errors.New("no question is asked")
	case len(modes) > 0 && !slices.Contains(modes, q.Mode()):
		return nil, fmt.Errorf("this question is answered by %s", q.Mode())
	}
	return q, nil
}

// Choose answers a question picked from its choices with choice i.
func (r *Run) Choose(i int) error {
	q, err := r.question(rpg.ModeChoose)
	if err != nil {
		return err
	}
	if i < 0 || i >= len(q.Choices) {
		return fmt.Errorf("no choice %d", i)
	}
	r.Battle.Selected = i
	correct, dmg := r.Battle.Answer(i)
	r.answered(q, q.Choices[i], correct, dmg)
	return nil
}

// Answer answers a typed question (its pinyin, or the word written).
func (r *Run) Answer(text string) error {
	q, err := r.question(rpg.ModePinyin, rpg.ModeWrite)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("type an answer first")
	}
	correct, dmg := r.Battle.AnswerText(text)
	r.answered(q, text, correct, dmg)
	return nil
}

// AnswerWritten answers a written question with what a handwriting
// recogniser read, likeliest first: the first reading the question
// accepts, else the likeliest, so a fair hand isn't marked wrong for one
// misreading.
func (r *Run) AnswerWritten(readings []string) error {
	q, err := r.question(rpg.ModeWrite)
	if err != nil {
		return err
	}
	var pick string
	for _, s := range readings {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if pick == "" {
			pick = s
		}
		if q.Accepts(s) {
			pick = s
			break
		}
	}
	if pick == "" {
		return errors.New("nothing was read: write the character again, or type it")
	}
	return r.Answer(pick)
}

// TimeOut answers the question wrong: a burning enemy's time ran out.
func (r *Run) TimeOut() error {
	q, err := r.question()
	if err != nil {
		return err
	}
	if r.Phase == PhaseGrammar {
		return r.grammarTurn(false)
	}
	dmg := r.Battle.TimeOut()
	r.answered(q, "(time ran out)", false, dmg)
	return nil
}

// UseAbility uses a party ability that waits to be used: Wukong's reveal
// strikes out two wrong choices. The others work by themselves.
func (r *Run) UseAbility(effect string) error {
	if _, err := r.question(rpg.ModeChoose); err != nil {
		return err
	}
	if effect != "reveal" {
		return fmt.Errorf("%s works by itself", effect)
	}
	if !r.Battle.Reveal() {
		return errors.New("no reveal is left for this question")
	}
	r.Last = &Turn{Correct: true, Event: "孙悟空's fiery eyes see through two lies!"}
	return nil
}

// answered records an answer, then readies the next question or ends the
// battle.
func (r *Run) answered(q *rpg.CombatQuestion, answer string, correct bool, dmg int) {
	r.err = last(r.err, Record(r.Store, &r.session, r.reviewed, q, answer, correct))
	r.Last = &Turn{Correct: correct, Damage: dmg, Answer: answer, Right: q.CorrectAnswer(), Event: r.Battle.Event,
		Chinese: q.Chinese, Pinyin: q.Pinyin, English: q.English, Hints: q.Hints}
	if correct {
		r.toGrammar()
	}
	r.next()
}

// next readies the next question, or ends the battle.
func (r *Run) next() {
	if r.Battle.Settle() {
		r.end()
		return
	}
	r.ask()
}

// end saves the battle and says how it ended: a win keeps the wounds and
// may clear the stage, which brings any companion who joins at it; a loss
// carries the pilgrim back to the last town.
func (r *Run) end() {
	b := r.Battle
	won := b.PlayerWon()
	res := &Result{Won: won, XP: b.XPEarned, Accuracy: b.Accuracy(), MaxCombo: b.MaxCombo, Err: r.err}
	if won && r.For.Road {
		res.Err = last(res.Err, KeepWounds(r.Store, b)) // before saving: the session's fresh answers then heal
	}
	res.Err = last(res.Err, r.save(&res.Paid))
	switch {
	case won && r.For.Stage != nil && r.For.LastFoe:
		res.Cleared, res.Joined = r.For.Stage.Number, joinAt(r.For.Stage.Number)
	case won && r.For.Stage != nil:
		res.Next = r.Opponent(r.Foe + 1)
	case !won && r.For.Road:
		res.Fell = true
		res.Err = last(res.Err, Fall(r.Store, b))
	}
	r.Result = res
}

// saveResult saves a finished battle whose save failed, from where it
// stopped, and keeps the result's error in step: nil once it lands.
func (r *Run) saveResult() error {
	if r.saved {
		return nil
	}
	err := r.save(&r.Result.Paid)
	r.Result.Err = err
	return err
}

// joinAt is who joins the party for clearing stage n.
func joinAt(n int) []journey.Companion {
	var out []journey.Companion
	for _, c := range journey.Party(map[int]string{n: ""}) {
		if c.Stage == n {
			out = append(out, c)
		}
	}
	return out
}

// save writes the battle's session, once.
func (r *Run) save(paid *Paid) error {
	if r.saved || len(r.session.Items) == 0 {
		return nil
	}
	saved, p, err := Save(r.Store, r.Battle, r.For, &r.session)
	r.saved, *paid = saved, p
	return err
}

// Opponent is the name of the stage's foe-th foe.
func (r *Run) Opponent(foe int) string {
	if foe < len(r.Gauntlet) {
		return r.Gauntlet[foe].Name
	}
	return r.For.Stage.Opponent.Name
}

// SkipToDemon puts a stage's battle straight on its demon, past the
// soldiers: for the app's UI tests (-boss-first), which can't win a
// gauntlet to reach a boss's written question.
func (r *Run) SkipToDemon() error {
	if r.For.Stage == nil || r.For.LastFoe {
		return nil
	}
	r.Foe, r.For.LastFoe = len(r.Gauntlet), true
	r.Battle = StageBattle(r.cards, *r.For.Stage, r.Gauntlet, r.Foe, r.mastered)
	return r.begin()
}

// NextFoe goes on to the stage's next fight once a soldier falls, the HP
// left carried in with a little rest.
func (r *Run) NextFoe() error {
	if r.Result == nil {
		return errNotOver
	}
	if !r.Result.Won || r.For.Stage == nil || r.For.LastFoe {
		return errors.New("there is no next foe")
	}
	if err := r.saveResult(); err != nil { // the next fight starts a new session
		return fmt.Errorf("the last fight isn't saved yet: %w", err)
	}
	hp := r.Battle.Player.HP
	r.Foe++
	r.For.LastFoe = r.Foe >= len(r.Gauntlet)
	r.Battle = StageBattle(r.cards, *r.For.Stage, r.Gauntlet, r.Foe, r.mastered)
	reviewed := r.reviewed
	err := r.begin()
	// The foes share the stage's cards, copied when it began: a word one foe
	// rescheduled is built on, or after a miss left, as within a battle (#601).
	r.reviewed = reviewed
	r.Battle.Player.HP = Rested(hp, r.Battle.Player.MaxHP)
	return err
}

// Leave flees the battle: the wounds and the answers so far are kept. One
// that fails can be called again. The wounds go first, and the answers
// only after them: saving the answers heals, which wounds kept later
// would undo. A battle over whose save failed is saved again (#254).
func (r *Run) Leave() error {
	if r.saved {
		return nil
	}
	if r.Result != nil {
		return r.saveResult()
	}
	if r.For.Road {
		if err := KeepWounds(r.Store, r.Battle); err != nil {
			return err
		}
	}
	return r.SaveAnswers()
}

// SaveAnswers saves the answers of a battle that was left unsaved, without
// its wounds: the pilgrim may have rested since.
func (r *Run) SaveAnswers() error {
	if r.Result != nil {
		return r.saveResult()
	}
	var paid Paid
	return r.save(&paid)
}
