package wiki

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// studyFile keeps the day's study bookkeeping, shared by every journey:
// which words have already paid today, the daily bonus, bounty progress
// and streak shields. Study belongs to the learner, not to one journey.
const studyFile = "study.yaml"

type studyRecord struct {
	DailyPaid    string         `yaml:"daily_paid,omitempty"`    // the day the daily bonus was last paid
	PaidDay      string         `yaml:"paid_day,omitempty"`      // the day PaidCards covers
	PaidCards    []string       `yaml:"paid_cards,omitempty"`    // cards already paid for that day
	TallyDay     string         `yaml:"tally_day,omitempty"`     // the day Tally counts
	Tally        map[string]int `yaml:"tally,omitempty"`         // fresh progress toward today's bounties
	BountiesPaid []string       `yaml:"bounties_paid,omitempty"` // today's bounties already paid
	Shields      int            `yaml:"shields,omitempty"`       // streak shields held
	Shielded     []string       `yaml:"shielded,omitempty"`      // missed days a shield covered
	FreqDay      string         `yaml:"freq_day,omitempty"`      // the day frequency words were last introduced
	Assessed     string         `yaml:"assessed,omitempty"`      // the day the level check was last taken
	AheadDay     string         `yaml:"ahead_day,omitempty"`     // the day Ahead counts
	Ahead        int            `yaml:"ahead,omitempty"`         // new words studied ahead that day (gentle.go)
}

func (s *Store) readStudy() (studyRecord, error) {
	var rec studyRecord
	err := s.readYAML(studyFile, &rec)
	return rec, err
}

func (s *Store) writeStudy(rec studyRecord) error { return s.writeYAML(studyFile, rec) }

// writeStudyAndJourney saves the study bookkeeping and the journey in one
// transaction: both or neither.
func (s *Store) writeStudyAndJourney(study studyRecord, rec journeyRecord) error {
	sb, err := yaml.Marshal(study)
	if err != nil {
		return fmt.Errorf("encode %s: %w", studyFile, err)
	}
	jb, err := yaml.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode %s: %w", s.journeyDoc(), err)
	}
	db, err := s.progress()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	if err := putDoc(tx, studyFile, sb); err != nil {
		return err
	}
	if err := putDoc(tx, s.journeyDoc(), jb); err != nil {
		return err
	}
	return tx.Commit()
}
