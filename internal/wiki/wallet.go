package wiki

import (
	"slices"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/model"
)

// Wallet holds the journey's two currencies: copper cash (铜钱 tóngqián),
// earned by studying and fighting, and silver ingots (元宝 yuánbǎo), the
// rare reward for bosses and milestones.
type Wallet struct {
	Tongqian int `yaml:"tongqian,omitempty"`
	Yuanbao  int `yaml:"yuanbao,omitempty"`
}

const (
	// DailyGoal is how many answers in a day earn the daily bonus.
	DailyGoal = 20
	// dailyBonus is the copper paid for reaching the goal, plus one coin per
	// day of the streak, up to streakBonusCap.
	dailyBonus     = 10
	streakBonusCap = 10
)

// Wallet returns the coins saved so far.
func (s *Store) Wallet() (Wallet, error) {
	rec, err := s.readJourney()
	return rec.Coins, err
}

// Earn adds coins to the wallet.
func (s *Store) Earn(w Wallet) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	if w == (Wallet{}) {
		return nil
	}
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	rec.Coins.Tongqian += w.Tongqian
	rec.Coins.Yuanbao += w.Yuanbao
	return s.writeJourney(rec)
}

// payForSession pays a copper coin for each card answered right in a
// session just saved, once per card per day, so repeating easy words earns
// nothing; and the daily bonus the first time today's answers reach the goal.
// Each of those fresh answers also heals the pilgrim's wounds.
//
// Which words have paid is shared by every journey (study.yaml); the coins
// go to the journey being played.
func (s *Store) payForSession(sess model.Session) error {
	study, err := s.readStudy()
	if err != nil {
		return err
	}
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	now := sess.EndedAt // the session's own day, not whenever it is saved
	if now.IsZero() {
		now = time.Now()
	}
	today := now.Format(dateFmt)
	if study.PaidDay != today {
		// The day's first session: shields cover any days missed since the last.
		s.shieldGap(&study, now)
		study.PaidDay, study.PaidCards = today, nil
	}
	var fresh int
	study.PaidCards, fresh = payCards(study.PaidCards, sess)
	pay := Wallet{Tongqian: fresh}
	tally(&study, &rec, today, sess.Type+"_right", fresh)
	// The session's file is saved, so today's stats count it; the streak
	// counts the shields just added.
	if study.DailyPaid != today && s.TodayStats(now).CardsReviewed >= DailyGoal {
		pay.Tongqian += dailyBonus + min(s.streak(append(study.Shielded, study.Rested...), now), streakBonusCap)
		study.DailyPaid = today
	}
	rec.Wounds = max(rec.Wounds-studyHeal*fresh, 0) // recall restores the pilgrim
	rec.Coins.Tongqian += pay.Tongqian
	// What's paid and the purse are saved together, so a failed save leaves
	// the coins still to pay.
	return s.writeYAMLs(map[string]any{studyFile: study, s.journeyDoc(): rec})
}

// payCards adds to paid, the cards already paid for today, those answered
// right in sess that aren't yet, and returns how many it added: a copper each.
func payCards(paid []string, sess model.Session) ([]string, int) {
	n := 0
	for _, it := range sess.Items {
		if it.Correct && !slices.Contains(paid, it.CardID) {
			paid = append(paid, it.CardID)
			n++
		}
	}
	return paid, n
}

// FreshAnswers is how many of sess's right answers saving it would pay
// for: cards not yet paid for today. A daily bonus paid in the same save
// isn't one, so a battle can tell a fresh win from a bonus (#694).
func (s *Store) FreshAnswers(sess model.Session) (int, error) {
	study, err := s.readStudy()
	if err != nil {
		return 0, err
	}
	var paid []string
	if study.PaidDay == time.Now().Format(dateFmt) {
		paid = slices.Clone(study.PaidCards)
	}
	_, n := payCards(paid, sess)
	return n, nil
}

// Spend takes coins from the purse, or returns ErrCantAfford.
func (s *Store) Spend(w Wallet) error {
	s.editMu.Lock()
	defer s.editMu.Unlock()
	rec, err := s.readJourney()
	if err != nil {
		return err
	}
	if rec.Coins.Tongqian < w.Tongqian || rec.Coins.Yuanbao < w.Yuanbao {
		return ErrCantAfford
	}
	rec.Coins.Tongqian -= w.Tongqian
	rec.Coins.Yuanbao -= w.Yuanbao
	return s.writeJourney(rec)
}
