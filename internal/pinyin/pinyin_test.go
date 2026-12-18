package pinyin

import (
	"reflect"
	"testing"
)

func TestSyllables(t *testing.T) {
	cases := map[string][]string{
		"Wǒ xǐhuan chī miàntiáo.":   {"Wǒ", "xǐ", "huan", "chī", "miàn", "tiáo"},
		"Xī'ān hěn yuǎn":            {"Xī", "ān", "hěn", "yuǎn"},
		"kěnéng, Shànghǎi!":         {"kě", "néng", "Shàng", "hǎi"},
		"yìdiǎnr":                   {"yì", "diǎn", "r"},
		"Mary hé lǜchá":             {"hé", "lǜ", "chá"}, // Mary isn't pinyin
		"Zhōngguó-rén, xuésheng ma": {"Zhōng", "guó", "rén", "xué", "sheng", "ma"},
		"I live in Běijīng":         {"Běi", "jīng"}, // i, u and ü finals are written yi, wu, yu alone
		"ui and ing, ong":           nil,
		"ài ǒu ér è":                {"ài", "ǒu", "ér", "è"},
	}
	for in, want := range cases {
		if got := Syllables(in); !reflect.DeepEqual(got, want) {
			t.Errorf("Syllables(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestForHan(t *testing.T) {
	got := ForHan("我喝一点儿茶。", "Wǒ hē yìdiǎnr chá.")
	want := []string{"Wǒ", "hē", "yì", "diǎn", "r", "chá"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := ForHan("这儿好", "zhèr hǎo"); !reflect.DeepEqual(got, []string{"zhè", "r", "hǎo"}) {
		t.Errorf("erhua on the syllable: %q", got)
	}
	if got := ForHan("你好吗", "nǐ hǎo"); got != nil {
		t.Errorf("a missing syllable should not pair: %q", got)
	}
}

func TestNumberedAndSlug(t *testing.T) {
	if got := Numbered("lǜ"); got != "lv4" {
		t.Errorf("Numbered(lǜ) = %q", got)
	}
	if got := Numbered("ma"); got != "ma5" {
		t.Errorf("Numbered(ma) = %q", got)
	}
	if got := Slug("Wèn hǎo"); got != "wen4-hao3" {
		t.Errorf("Slug = %q", got)
	}
	if got := Numbered("hao3"); got != "hao3" {
		t.Errorf("Numbered(hao3) = %q", got)
	}
	for text, want := range map[string]string{
		"ni3 hao3":      "ni3-hao3",
		"ni3hao3":       "ni3-hao3",
		"lv4":           "lv4",
		"nǐ hao3":       "ni3-hao3",
		"hao3 hao3 hao": "hao3-hao3-hao5",
		"Nǐ hǎo!":       "ni3-hao3",
		"xie4xie":       "xie4-xie5",
		"Lesson 2024":   "",
	} {
		if got := Slug(text); got != want {
			t.Errorf("Slug(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestDict(t *testing.T) {
	d := NewDict()
	d.Add("老师", "lǎoshī")
	d.AddText("老人喝水", "lǎorén hē shuǐ")
	if got := d.Word("老师"); got != "lǎoshī" {
		t.Errorf("a learned word: %q", got)
	}
	if got := d.Word("水老"); got != "shuǐlǎo" {
		t.Errorf("composed from characters: %q", got)
	}
	if got := d.Word("猫"); got != "" {
		t.Errorf("an unknown character: %q", got)
	}
}

// 嗯 ǹg, 呣 m̀ and 噷 hm are syllables of their own, with no vowel.
func TestInterjections(t *testing.T) {
	cases := map[string][]string{
		"Ǹg, wǒ zhīdào.": {"Ǹg", "wǒ", "zhī", "dào"},
		"ńg? ňg":         {"ńg", "ňg"},
		"m̀, hm, hng":    {"m̀", "hm", "hng"},
		"ḿ":              {"ḿ"},
		"5 m, n":         nil, // unmarked m and n are letters, not syllables
	}
	for in, want := range cases {
		if got := Syllables(in); !reflect.DeepEqual(got, want) {
			t.Errorf("Syllables(%q) = %q, want %q", in, got, want)
		}
	}
	if got := ForHan("嗯，好。", "Ǹg, hǎo."); !reflect.DeepEqual(got, []string{"Ǹg", "hǎo"}) {
		t.Errorf("ForHan(嗯) = %q", got)
	}
	if got := Slug("ǹg m̄"); got != "ng4-m1" {
		t.Errorf("Slug = %q", got)
	}
	if !HasToneMark("ǹg") || !HasToneMark("m̀") || HasToneMark("hm") {
		t.Error("HasToneMark on a syllable with no vowel")
	}
}

// A tone mark typed as a combining mark after its vowel (Unicode NFD, as
// some keyboards and OCR write it) marks that vowel, like the precomposed one.
func TestCombiningMarks(t *testing.T) {
	hao := "hǎo"      // hǎo
	lv := "lǜ"       // lǜ
	nver := "nǚ'ér" // nǚ'ér
	if got := Syllables(hao + " " + lv); !reflect.DeepEqual(got, []string{hao, lv}) {
		t.Errorf("Syllables = %q", got)
	}
	if got := Slug(hao + " " + lv + " " + nver); got != "hao3-lv4-nv3-er2" {
		t.Errorf("Slug = %q", got)
	}
	if !HasToneMark(hao) {
		t.Error("HasToneMark(hao) = false")
	}
	if got := ForHan("好", hao); !reflect.DeepEqual(got, []string{hao}) {
		t.Errorf("ForHan = %q", got)
	}
}

// A 儿 seen mostly as erhua reads ér at the start of a word not learned
// whole, not "r"; after another character it ends that syllable.
func TestDictWordReadsALeadingErhuaErAsEr(t *testing.T) {
	d := NewDict()
	d.Add("哪儿", "nǎr")
	d.AddText("一点儿", "yìdiǎnr")
	d.Add("童", "tóng")
	d.Add("这", "zhè")
	for w, want := range map[string]string{"儿童": "értóng", "这儿": "zhèr", "哪儿": "nǎr"} {
		if got := d.Word(w); got != want {
			t.Errorf("Word(%s) = %q, want %q", w, got, want)
		}
	}
}
