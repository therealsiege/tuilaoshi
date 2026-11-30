package mobile

import (
	"errors"
	"fmt"
	"time"

	"github.com/therealsiege/tuilaoshi/internal/festivals"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	"github.com/therealsiege/tuilaoshi/internal/model"
	"github.com/therealsiege/tuilaoshi/internal/pinyin"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// The festivals quiz (节日) on the phone, by the Mac's rules
// (internal/festivals): Festival shows the festival on now or the next
// one, FestivalAsk opens one of its questions with the choices shuffled,
// and FestivalAnswer answers it. Each returns the whole screen as JSON.

type glossedText struct {
	Text   string `json:"text"`
	Pinyin string `json:"pinyin,omitempty"`
}

type festivalWord struct {
	Chinese string `json:"chinese"`
	Pinyin  string `json:"pinyin"`
	Meaning string `json:"meaning"`
}

type festivalQuestion struct {
	glossedText
	State string `json:"state"` // open, done or locked (missed today)
}

type festivalAsking struct {
	N        int           `json:"n"`
	Question glossedText   `json:"question"`
	Choices  []glossedText `json:"choices"`
	Answered int           `json:"answered"` // the choice taken, or -1
	Right    int           `json:"right"`    // the right choice once answered, else -1
}

type festivalOut struct {
	OK          bool               `json:"ok"` // a festival ahead at all
	Name        string             `json:"name,omitempty"`
	Pinyin      string             `json:"pinyin,omitempty"`
	English     string             `json:"english,omitempty"`
	Date        string             `json:"date,omitempty"`
	Days        int                `json:"days"`
	On          bool               `json:"on"`
	Desc        string             `json:"desc,omitempty"`
	Text        string             `json:"text,omitempty"` // the story, only while it is on
	TextEnglish string             `json:"textEnglish,omitempty"`
	Words       []festivalWord     `json:"words"`
	Questions   []festivalQuestion `json:"questions"`
	Added       int                `json:"added"`
	QuestionPay int                `json:"questionPay"`
	FestivalPay int                `json:"festivalPay"`
	Ingots      int                `json:"ingots"`
	Claimed     bool               `json:"claimed"`
	Asking      *festivalAsking    `json:"asking,omitempty"`
	Note        string             `json:"note,omitempty"`
	Paid        bool               `json:"paid,omitempty"` // copper was earned by this answer
}

// festivalAsk is the question open: its shuffled choices, and the answer.
type festivalAsk struct {
	n        int
	choices  []string
	right    int
	answered int
}

// festivalNow is now, or the day the UI tests set (FestivalDay).
func (c *Core) festivalNow() time.Time {
	if !c.festivalDay.IsZero() {
		return c.festivalDay
	}
	return time.Now()
}

// FestivalDay makes the festivals quiz take day (YYYY-MM-DD) as today, so
// UI tests can visit a festival; "" goes back to the real day.
func (c *Core) FestivalDay(day string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if day == "" {
		c.festivalDay = time.Time{}
		return nil
	}
	at, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return err
	}
	c.festivalDay = at.Add(10 * time.Hour)
	return nil
}

// Festival is the festival on now, or the next one, as JSON. While one is
// on its words join the reviews, and its story and questions show.
func (c *Core) Festival() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.festivalAsk = nil
	v, err := festivals.Open(c.store, c.festivalNow())
	if err != nil {
		return "", err
	}
	return c.festivalJSON(v, festivalOut{})
}

// FestivalAsk opens question n of the festival on now; one answered, or
// missed today, stays shut and the note says why.
func (c *Core) FestivalAsk(n int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.festivalNow()
	v, err := festivals.Open(c.store, now)
	if err != nil {
		return "", err
	}
	if why := v.Refusal(n); why != "" {
		c.festivalAsk = nil
		return c.festivalJSON(v, festivalOut{Note: why})
	}
	choices, right := v.Shuffle(n, now.UnixNano())
	c.festivalAsk = &festivalAsk{n: n, choices: choices, right: right, answered: -1}
	return c.festivalJSON(v, festivalOut{})
}

// FestivalAnswer takes choice i for the open question: right pays, and
// the second right pays the festival's reward; a miss shuts it until
// tomorrow.
func (c *Core) FestivalAnswer(i int) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a := c.festivalAsk
	if a == nil || a.answered >= 0 {
		return "", errors.New("no festival question is open")
	}
	if i < 0 || i >= len(a.choices) {
		return "", fmt.Errorf("no choice %d", i)
	}
	now := c.festivalNow()
	v, err := festivals.Open(c.store, now)
	if err != nil {
		return "", err
	}
	if why := v.Refusal(a.n); why != "" {
		c.festivalAsk = nil
		return c.festivalJSON(v, festivalOut{Note: why})
	}
	a.answered = i
	note, err := v.Answer(c.store, a.n, i == a.right, now)
	if err != nil {
		return "", err
	}
	if note == "" && i == a.right {
		note = fmt.Sprintf("Right! +%d 铜钱", festivals.QuestionPay)
	} else if note == "" {
		note = "Not quite. Read it again and try tomorrow."
	}
	return c.festivalJSON(v, festivalOut{Note: note, Paid: i == a.right})
}

func (c *Core) festivalJSON(v festivals.Visit, out festivalOut) (string, error) {
	out.OK, out.Words, out.Questions = v.OK, []festivalWord{}, []festivalQuestion{}
	out.QuestionPay, out.FestivalPay, out.Ingots = festivals.QuestionPay, festivals.FestivalPay, festivals.FestivalIngots
	if !v.OK {
		return marshal(out)
	}
	o := v.Occ
	vocab := []model.Card{}
	for _, w := range o.Words {
		out.Words = append(out.Words, festivalWord{w.Chinese, w.Pinyin, w.Meaning})
		vocab = append(vocab, model.Card{Chinese: w.Chinese, Pinyin: w.Pinyin, English: w.Meaning})
	}
	gloss, err := c.glosser(append(vocab, journey.StoryGlossary()...), pinyin.NewDict())
	if err != nil {
		return "", err
	}
	glossed := func(s string) glossedText { return glossedText{s, pinyinOf(gloss, s)} }
	now := c.festivalNow()
	out.Name, out.Pinyin, out.English, out.Date, out.Days, out.On, out.Desc =
		o.Name, pinyinOf(gloss, o.Name), o.English, wiki.FormatDate(o.Date), o.DaysUntil(now), v.On, o.Desc
	out.Added, out.Claimed = v.Added, v.Claimed
	if !v.On {
		return marshal(out)
	}
	out.Text, out.TextEnglish = o.Text, o.TextEnglish
	for i, q := range o.Questions {
		state := "open"
		switch v.State(i) {
		case wiki.QuestDone:
			state = "done"
		case wiki.QuestLocked:
			state = "locked"
		}
		out.Questions = append(out.Questions, festivalQuestion{glossed(q.Question), state})
	}
	if a := c.festivalAsk; a != nil {
		ask := &festivalAsking{N: a.n, Question: glossed(o.Questions[a.n].Question), Answered: a.answered, Right: -1}
		for _, ch := range a.choices {
			ask.Choices = append(ask.Choices, glossed(ch))
		}
		if a.answered >= 0 {
			ask.Right = a.right
		}
		out.Asking = ask
	}
	return marshal(out)
}
