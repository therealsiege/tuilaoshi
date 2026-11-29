package main

import (
	"testing"
	"time"
)

// heardAt makes a transcript: each character a quarter second, from at.
func heardAt(text string, at time.Duration) []timedChar {
	var out []timedChar
	for _, r := range hanOnly(text) {
		out = append(out, timedChar{r, at, at + 250*time.Millisecond})
		at += 250 * time.Millisecond
	}
	return out
}

func TestTimeLines(t *testing.T) {
	lines := []Line{{Chinese: "你好！"}, {Chinese: "你去哪儿？"}, {Chinese: "我去公园。"}}
	// The track reads a word list first, then the text; the middle line
	// is misheard entirely.
	heard := append(heardAt("公园朋友散步", 0), heardAt("你好", 10*time.Second)...)
	heard = append(heard, heardAt("咖啡店里", 11*time.Second)...)
	heard = append(heard, heardAt("我去公园", 13*time.Second)...)
	start, end, ok := timeLines(lines, heard)
	if !ok {
		t.Fatal("not found")
	}
	if start != 10*time.Second-400*time.Millisecond || end != 14*time.Second+700*time.Millisecond {
		t.Errorf("clip %v-%v", start, end)
	}
	if !lines[0].Timed || lines[1].Timed || !lines[2].Timed {
		t.Errorf("timed %t %t %t", lines[0].Timed, lines[1].Timed, lines[2].Timed)
	}
	if lines[0].Start != 400*time.Millisecond || lines[2].Start != 3400*time.Millisecond {
		t.Errorf("starts %v %v", lines[0].Start, lines[2].Start)
	}
	if lines[1].Start != lines[0].End || lines[1].End != lines[2].Start {
		t.Errorf("the untimed line should fill the gap: %v-%v", lines[1].Start, lines[1].End)
	}
}

func TestTimeLinesNotInTrack(t *testing.T) {
	lines := []Line{{Chinese: "你好！"}, {Chinese: "我去公园。"}}
	if _, _, ok := timeLines(lines, heardAt("咖啡店里有人", 0)); ok {
		t.Error("a track without the text should not time it")
	}
}

func TestAlignEnglish(t *testing.T) {
	lines := []Line{{Chinese: "今天天气很好。"}, {Chinese: "我们去公园吧。"}, {Chinese: "好！"}}
	got := alignEnglish(lines, []string{"The weather is lovely today, so let's go to the park.", "Great!"})
	if len(got) != 2 || got[0].Chinese != "今天天气很好。我们去公园吧。" || got[1].English != "Great!" {
		t.Errorf("aligned %+v", got)
	}
	one := alignEnglish([]Line{{Chinese: "好。"}}, []string{"Fine."})
	if one[0].English != "Fine." {
		t.Errorf("one to one %+v", one)
	}
}
