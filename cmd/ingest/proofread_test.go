package main

import (
	"testing"
	"time"
)

// Synthetic lines, written for the tests: a scan's reading and what
// whisper might hear.

func testKnow(read map[rune]string, words ...string) proofKnow {
	known := map[string]bool{}
	for _, w := range words {
		known[w] = true
	}
	return proofKnow{
		readings: func(r rune) []string { return []string{read[r]} },
		known:    known,
		visual:   lookalikes(),
	}
}

func TestHeardAlign(t *testing.T) {
	at := heardAlign([]rune("我己经到"), []rune("嗯我已经到了"))
	want := []int{1, 2, 3, 4}
	for i := range want {
		if at[i] != want[i] {
			t.Fatalf("at %v", at)
		}
	}
	if at := heardAlign([]rune("你好吗"), []rune("你吗")); at[0] != 0 || at[1] != -1 || at[2] != 1 {
		t.Errorf("a character unheard: %v", at)
	}
}

func TestProofLine(t *testing.T) {
	read := map[rune]string{'我': "wo", '己': "ji", '已': "yi", '经': "jing", '到': "dao", '了': "le",
		'他': "ta", '在': "zai", '再': "zai", '家': "jia", '看': "kan", '买': "mai", '书': "shu",
		'未': "wei", '末': "mo", '来': "lai", '大': "da", '人': "ren", '入': "ru"}
	k := testKnow(read, "已经", "买书", "未来", "末来")
	for _, c := range []struct {
		name, han, heard, want string
		low                    []bool
		kind                   findingKind
		agree                  bool
	}{
		{"alike", "我己经到了", "我已经到了", "我已经到了", nil, fixed, false},
		{"homophone", "他在家", "他再家", "他在家", nil, homophone, false},
		{"misheard", "我看书", "我买书", "我看书", nil, misheard, false},
		{"low confidence", "我看书", "我买书", "我买书", []bool{false, true, false}, fixed, false},
		{"both words", "未来", "末来", "未来", nil, flagged, false},
		{"no word", "大人", "大入", "大人", nil, flagged, false},
		{"same", "他在家", "他在家", "他在家", nil, 0, true},
	} {
		out, agree, fs := proofLine([]rune(c.han), []rune(c.heard), c.low, k)
		if string(out) != c.want || agree != c.agree {
			t.Errorf("%s: got %q agree %t", c.name, string(out), agree)
		}
		if !c.agree && (len(fs) != 1 || fs[0].Kind != c.kind) {
			t.Errorf("%s: findings %+v", c.name, fs)
		}
	}
}

func TestHeardWordNeedsTheWholeWord(t *testing.T) {
	// whisper heard 已 but not the 经 beside it: no fix
	k := testKnow(map[rune]string{'己': "ji", '已': "yi", '经': "jing", '今': "jin"}, "已经")
	if out, _, fs := proofLine([]rune("己经"), []rune("已今"), nil, k); string(out) != "己经" || fs[0].Kind != flagged {
		t.Errorf("got %q %+v", string(out), fs)
	}
}

func TestWithHan(t *testing.T) {
	if got := withHan("我己经到了！", []rune("我已经到了")); got != "我已经到了！" {
		t.Errorf("got %q", got)
	}
}

func TestSRTRoundTrip(t *testing.T) {
	lines := []Line{
		{Speaker: "小王", Chinese: "你好！", Pinyin: "Nǐ hǎo!", Start: 400 * time.Millisecond, End: 1234 * time.Millisecond},
		{Chinese: "他说：好。", Pinyin: "Tā shuō: hǎo.", Start: 2 * time.Second, End: 61*time.Second + 5*time.Millisecond},
		{Chinese: "", Pinyin: "", Start: 62 * time.Second, End: 63 * time.Second},
	}
	zh := srt(lines, func(x Line) string {
		if x.Speaker != "" {
			return x.Speaker + "：" + x.Chinese
		}
		return x.Chinese
	})
	cues, err := parseSRT(zh)
	if err != nil || len(cues) != 3 {
		t.Fatalf("cues %d, %v", len(cues), err)
	}
	if cues[1].start != 2*time.Second || cues[1].end != 61*time.Second+5*time.Millisecond || cues[2].text != "" {
		t.Errorf("cues %+v", cues)
	}
	sp, rest := splitSpeaker(cues[0].text, "Nǐ hǎo!")
	if sp != "小王" || rest != "你好！" {
		t.Errorf("speaker %q %q", sp, rest)
	}
	if sp, rest := splitSpeaker(cues[1].text, "Tā shuō: hǎo."); sp != "" || rest != "他说：好。" {
		t.Errorf("a colon of the text: %q %q", sp, rest)
	}
}

func TestLowChars(t *testing.T) {
	idx := map[string]float32{"我们是": 1, "们是好": 0.3, "是好朋": 0.3}
	low := lowChars([]rune("我们是好朋"), idx)
	want := []bool{false, false, false, true, true}
	for i := range want {
		if low[i] != want[i] {
			t.Fatalf("low %v", low)
		}
	}
}

func TestLineWindows(t *testing.T) {
	var heard []timedChar
	for i, r := range []rune("嗯你好吗我很好呢") {
		heard = append(heard, timedChar{r: r, start: time.Duration(i) * time.Second, end: time.Duration(i+1) * time.Second})
	}
	w := lineWindows([]Line{{Chinese: "你好吗？"}, {Chinese: "我很好。"}}, heard)
	if string(w[0]) != "嗯你好吗" || string(w[1]) != "我很好呢" {
		t.Errorf("windows %q %q", string(w[0]), string(w[1]))
	}
}
