package main

import (
	"strings"
	"testing"
)

// findings checks a synthetic content file and gives its findings as text.
func findings(t *testing.T, name, content string) string {
	t.Helper()
	var b strings.Builder
	for _, f := range checkFile(name+".yaml", name, []byte(content)) {
		b.WriteString(f.String() + "\n")
	}
	return b.String()
}

func expect(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("findings lack %q:\n%s", w, got)
		}
	}
	if n := strings.Count(got, "\n"); n != len(want) {
		t.Errorf("%d findings, want %d:\n%s", n, len(want), got)
	}
}

func TestRiddlesFindTraditionalPinyinAndMissingEnglish(t *testing.T) {
	got := findings(t, "riddles", `- riddle: 一口咬掉牛尾巴
  answer: 告
  pinyin: gào
  english: One mouth bites off the ox's tail.
- riddle: 這是什么
  answer: 好
  pinyin: hao3
  english: What is this?
- riddle: 半个月亮
  answer: 好
  pinyin: haǒ
- riddle: 千里相逢
  answer: 好
  pinyin: hăo
  english: Meeting after a thousand li.
- riddle: 一加一
  answer: 好
  pinyin: nǐ hǎo
  english: One plus one.
  englsh: typo
`)
	expect(t, got,
		"riddles.yaml:5: traditional: 這→这",
		`riddles.yaml:7: pinyin: tone number "hao3"`,
		"riddles.yaml:9: english: riddle, answer has no english",
		"riddles.yaml:11: pinyin: tone mark on the wrong vowel of haǒ",
		`riddles.yaml:14: pinyin: "ă" is not a pinyin letter`,
		`riddles.yaml:18: pinyin: "nǐ hǎo" doesn't pair`,
		"riddles.yaml:20: schema: field englsh not found",
	)
}

// 嗯 ǹg has no vowel: its mark sits on the n, and it pairs with 嗯.
func TestPinyinWithNoVowelIsPinyin(t *testing.T) {
	got := findings(t, "riddles", `- riddle: 嗯，好
  answer: 好
  pinyin: Ǹg, hǎo
  english: Mm, fine.
- riddle: 嗯
  answer: 嗯
  pinyin: Ńg?
  english: Hm?
`)
	expect(t, got)
}

func TestTheRepoWritesCitationTonesForYiAndBu(t *testing.T) {
	got := findings(t, "dialogue", `- speaker: 孙悟空
  english: Sun Wukong
  line: 一定不会，对不起。
  pinyin: Yídìng bú huì, duìbuqǐ.
  translation: Surely not, sorry.
- speaker: 猪八戒
  english: Zhu Bajie
  line: 一定不会。
  pinyin: Yīdìng bù huì.
  translation: Surely not.
`)
	expect(t, got,
		`dialogue.yaml:4: pinyin: 一 written "Yí"`,
		`dialogue.yaml:4: pinyin: 不 written "bú"`,
	)
}

func TestIdsAreUniqueAcrossTownsButOnlyWithinAnErrand(t *testing.T) {
	towns := findings(t, "towns", `- id: changan
  quests:
    - id: baker
- id: gao
  quests:
    - id: baker
- id: changan
`)
	expect(t, towns,
		`towns.yaml:6: id: id "baker" is used twice in [].quests[] (first at line 3)`,
		`towns.yaml:7: id: id "changan" is used twice in [] (first at line 1)`,
	)
	errands := findings(t, "errands", `- id: inn
  points:
    - {id: water, zh: 要热水, en: hot water}
- id: shop
  points:
    - {id: water, zh: 要热水, en: hot water}
    - {id: water, zh: 要冷水, en: cold water}
`)
	expect(t, errands, `errands.yaml:7: id: id "water" is used twice in [].points[] (first at line 6)`)
}

func TestParallelListsAndKEnglish(t *testing.T) {
	got := findings(t, "alms", `- text: 一位大娘站在家门口。
  english: An auntie stands at her door.
  choices: [请给一点儿斋饭。, 喂！]
  english_choices: [Please spare a little food.]
  thanks: 大娘笑了。
  thanks_english: The auntie smiles.
- text: 老板在门口。
  english: The owner is at the door.
  choices: [老板，打扰了。]
  english_choices: [Excuse me.]
  thanks: 老板笑了。
`)
	expect(t, got,
		"alms.yaml:3: english: choices has 2 items but its English list 1",
		"alms.yaml:7: english: thanks has no thanks_english",
	)
}

func TestEnglishQuotingChineseIsNotAChineseLine(t *testing.T) {
	if isChinese("Seven sisters of Silk Cave (盘丝洞).") || !isChinese("满月抛江 Cast into the River") {
		t.Error("isChinese misjudges a mixed line")
	}
}

func TestTheGameContentIsClean(t *testing.T) {
	fs, err := checkDir("../../internal/journey/content")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		t.Error(f)
	}
}
