# Proofread of the game's Chinese, November 2026

Every Chinese line in `internal/journey/content/` was read and checked without a native speaker. Each line was checked for grammar, naturalness, word choice and register, measure words, simplified characters, pinyin, whether the English matches, and whether names and events match the novel.

The sheet came from `go run ./cmd/proofsheet`. I read the YAML files themselves too, because the sheet leaves some lines out (see [Gaps in the proofsheet](#gaps-in-the-proofsheet)).

## Counts

| Category | Lines |
|---|---|
| Rows on the proofsheet | 2,249 |
| Checked, fine | 2,184 |
| Fixed (sheet rows with a `fixed:` note) | 38 |
| Doubtful, left unchanged (sheet rows with a `check:` note) | 27 |
| Checked but not on the sheet: scene text lines | 60 |
| Checked but not on the sheet: grammar-gate tile sentences | 145 |
| Checked but not on the sheet: `pinyin` fields | 438 |

The fixes break down as:

| Kind of fix | Edits |
|---|---|
| Chinese text | 27 |
| Pinyin only | 11 |
| English only | 1 |
| Total | 39 |

All 29 lines marked `original: true` in `episodes.yaml` match the Wikisource text of chapters 14, 27, 34, 59 and 100, ignoring punctuation. The only change to those lines is the character 著 → 着.

### Pinyin convention

The content writes 一 and 不 in their citation tones: *yī gè*, *bù yòng*, *bùduì*, *yī…jiù*. That holds for all but 8 places, which marked the tone change instead (*búcuò*, *yìzhí*, *yí lù*, …). Those 8 now use citation tones too, so the whole game is consistent. Diacritics are kept in display text, as before.

## Changes

| File | Before | After | Reason | Source |
|---|---|---|---|---|
| baigu.yaml (girl-rice text, choice) | 一堆白色的长虫在动 / 白色的长虫 (EN "long white worms") | 一堆白色的蛆虫在动 / 白色的蛆虫 (EN "white maggots") | 长虫 *chángchong* is colloquial for "snake". The novel's basket holds maggots. | [MDBG 长虫](https://www.mdbg.net/chinese/dictionary?page=worddict&wdqb=%E9%95%BF%E8%99%AB); novel ch. 27: 一罐子拖尾巴的长蛆 ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第027回)) |
| bestiary.yaml (白鹿精 title_eng) | State Preceptor of Bhikku Kingdom | Royal Father-in-law of Bhikku Kingdom | 国丈 means the king's father-in-law; a state preceptor is 国师 | towns.yaml already says "his father-in-law" |
| bonds.yaml (白龙马, 龙宫) | 走完这条路，我就能还清我的错。 | 走完这条路，我就能弥补我犯的错。 | 还清 goes with debts, not with 错 | editor's judgment |
| bonds.yaml (八戒, 天蓬元帅) | 管着十万水兵 (EN a hundred thousand) | 管着八万水兵 (EN eighty thousand) | The novel says 八万 | ch. 22: 掌管了八万水兵大众; ch. 29: 辖押八万水兵 ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第022回)) |
| dialogue.yaml (孙悟空, rest) | Búcuò búcuò! | Bùcuò bùcuò! | Citation tones, per the repo's convention | — |
| dialogue.yaml (沙悟净 ×2) | xínglǐ | xíngli | 行李 has a neutral second syllable, as the glossary already writes it | [MDBG 行李](https://www.mdbg.net/chinese/dictionary?page=worddict&wdqb=%E8%A1%8C%E6%9D%8E) |
| episodes.yaml (dragon-horse) | 你就变成一匹白马，帮唐僧走路吧。 | 你就变成一匹白马，驮唐僧去西天吧。 | "Help Tang Seng walk" is odd for a horse, which carries him (驮). The English already said "carry". | editor's judgment |
| episodes.yaml (great-sage) | 后来我才知道，这是一个最小的官！ | 后来我才知道，这是天上最小的官！ | 一个 doesn't go before a superlative | editor's judgment |
| episodes.yaml (great-sage) | 就回到花果山，自己叫齐天大圣。 | 就回到花果山，给自己起名叫齐天大圣。 | 自己叫X reads as "I'm called X"; the line means he named himself | editor's judgment |
| episodes.yaml (novel-27, original) | 手里提著是甚么东西？ | 手里提着是甚么东西？ | The traditional form 著 survived the conversion; simplified uses 着 for *zhe* | 通用规范汉字表 |
| episodes.yaml (novel-100) | 皇帝太宗亲自出来迎接 | 唐太宗亲自出来迎接 | 皇帝太宗 is unidiomatic | editor's judgment |
| grammar_gates.yaml (chechi example) | 三个道士还要和悟空比坐禅 | 三个道士还要和唐僧比坐禅 | In the novel Wukong says he can't sit still, and Tang Sanzang takes the meditation contest | ch. 46: 三藏忽的开言道：「我会坐禅。」 ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第046回)) |
| grammar_gates.yaml (heishui tile) | [船夫, 虽然很客气, 可是, 心里, 很坏] | [船夫, 虽然很客气, 可是, 心肠, 很坏] | 心里很坏 isn't idiomatic; the set phrase is 心肠很坏 | editor's judgment |
| grammar_gates.yaml (xiliang, dudi, xiaoleiyin pinyin) | búdàn…érqiě / yìbiān…yìbiān / búshì…érshì | bùdàn / yībiān / bùshì | Citation tones, like yī…jiù in the same file | — |
| lore.yaml (t1 pinyin) | mànchǎng | màncháng | 漫长 is *màncháng* | [MDBG 漫长](https://www.mdbg.net/chinese/dictionary?page=worddict&wdqb=%E6%BC%AB%E9%95%BF) |
| lore.yaml (t30) | 非常嫉妒，想要偷走它 (EN jealous) | 动了贪心，想要偷走它 (EN grew greedy) | The abbot coveted the robe; 嫉妒 means envy of a person | novel ch. 16 |
| lore.yaml (t81) | 经过了八十一个磨难 | 经历了八十一难 | 经历 is the verb for going through hardships; the set phrase is 八十一难 (towns.yaml already says 经历了八十一难) | editor's judgment |
| mysteries.yaml (songbird, 小李 flaw) | 茶馆七点才开门，以前门锁着 | 茶馆七点才开门，七点以前门锁着 | 以前 on its own means "in the past", not "before that" | editor's judgment |
| passport.yaml (jisai greeting) | 我们的宝塔被偷了 | 我们宝塔上的宝贝被偷了 | The relic on the pagoda was stolen, not the pagoda (the English already said so) | novel ch. 62 |
| riddles.yaml | 两个人坐在土上 → 坐 | 两个人在土上 → 坐 | The riddle contained its own answer | traditional riddle 二人土上坐 → 坐 |
| scenes.yaml (glossary 一直, 不罪) | yìzhí / bú zuì | yīzhí / bù zuì | Citation tones | — |
| towns.yaml (changan, xiliang stones) | yí lù píng ān / yí jiàn zhōng qíng | yī lù píng ān / yī jiàn zhōng qíng | Citation tones (the hint test is updated to match) | — |
| towns.yaml (baoxiang-princess text, question choice) | 在一个月夜赏花的时候不见了 / 十三年前赏花的时候 | 在八月十五的晚上赏月的时候不见了 / 十三年前赏月的时候 | The princess was carried off while admiring the moon on the night of the 15th of the 8th month | ch. 29: 十三年前八月十五日夜，玩月中间 ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第029回)) |
| towns.yaml (wuji desc) | 三年前这里大旱 | 五年前这里大旱 | The drought came five years before; the king was murdered three years before | ch. 37: 我这里五年前，天年干旱 ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第037回)) |
| tribulations.yaml (22) | 宝象国捉僧 | 宝象国捎书 | The name in the novel's list of tribulations | ch. 99 list ([Wikisource](https://zh.wikisource.org/wiki/西遊記/第099回)) |
| tribulations.yaml (28) | 号山逢大圣 | 号山逢怪 | Wukong is himself the Great Sage, so 逢大圣 makes no sense | ch. 99 list |
| tribulations.yaml (32) | 黑河沼陷 | 黑河沉没 | The name in the list | ch. 99 list |
| tribulations.yaml (35) | 祈雨凤仙 | 祛道兴僧 | 祈雨凤仙 garbles no. 72 (凤仙郡求雨). The description here is the Cart-Slow contests, which are no. 35 in the list. | ch. 99 list |
| tribulations.yaml (39) | 路逢大河 | 路逢大水 | The name in the list | ch. 99 list |
| tribulations.yaml (69) | 无底洞深 | 无底洞遭困 | The name in the list | ch. 99 list |
| tribulations.yaml (70) | 灭法国难 | 灭法国难行 | The name in the list | ch. 99 list |
| tribulations.yaml (71) | 隐雾山遇妖 | 隐雾山遇魔 | The name in the list | ch. 99 list |

Where the Chinese changed, the English and pinyin were updated to match. Four golden screens of the White Bone battle (`internal/ui/rpg/testdata/baigu-*.golden`) were regenerated with `make golden`; the diff is only 长虫 → 蛆虫 and "maggots".

## Doubtful, left unchanged

| File | Line | Question |
|---|---|---|
| bestiary.yaml | 黑熊精 title 黑风山主 | The novel calls him 黑大王 and 熊罴怪, never 黑风山主. Keep it, or use 黑大王? |
| bonds.yaml | 白龙马 告诉你他真正的名字：敖烈 | The novel never names the dragon horse; 敖烈 comes from later adaptations ([summary of sources](https://m.qidian.com/ask/qrhtupeskgt)). Fine as the game's own invention? |
| bonds.yaml | 卷帘大将 …打碎了一只琉璃杯 | Novel ch. 8: 失手打碎了玻璃盏. 琉璃杯 is the usual retelling. Switch to 玻璃盏? |
| lore.yaml | 一个猪妖抢走了村民的女儿做妻子 | In the novel Bajie married into the Gao family as a son-in-law (招赘) and later locked his wife away. 抢走 simplifies that. |
| scenes.yaml / grammar_gates.yaml | Scene 3 puts the baby on a 木板; the 把 gate has 木盆 and 渔夫把木盆拉到了岸边 | The game is inconsistent with itself. The novel's story has a plank, and the monk Faming of Jinshan Temple takes him in; no fisherman appears. Pick one version. |
| tribulations.yaml | 6 落坑折从 | The Wikisource text of ch. 99 has 折从落坑; other editions may differ |
| tribulations.yaml | 36 失落兵器, 37 会赴龙华, 38 天竺招婚 | This stretch doesn't follow the novel's list. 失落兵器 is no. 73 and 天竺招婚 is no. 78; 会赴龙华 isn't in the list (no. 74 is 会庆钉钯). The stages drive the regions, so reordering them is a design change, not a proofread. |
| tribulations.yaml | 53 祭赛国宝, 54 金光寺鬼, 56 取宝比丘, 57 小子城中, 76 天竺收玉兔 | None of these names is in the list (it has 赛城扫塔, 取宝救僧, …) |
| tribulations.yaml | 72 凌云渡脱胎, 78 凌云渡脱凡 | Two crossings at the same ford. The list has 凌云渡脱胎 once, as no. 80, and no. 72 is 凤仙郡求雨. |
| tribulations.yaml | 79 路经十万八千里 (and scene 79's title) | In ch. 99 this phrase closes the list; it isn't a tribulation (no. 79 is 铜台府监禁) |
| tribulations.yaml | 80 波生极乐天, 81 取经回大唐 | Not names from the list. The 81st (the turtle at Tongtian River, ch. 99) has no name in the novel. |
| tribulations.yaml | 17 location 四圣试禅心 | This is a chapter title, used here as a place |
| episodes.yaml | 那是佛祖送给我的 (the robe) | The robe reached Tang Sanzang through Guanyin and Taizong. Acceptable shorthand? |
| crossings.yaml | 请船家送你们过河 | The other choices are actions in the player's voice. Should it be 送我们? |
| dialogue.yaml | 白龙马 用力跺蹄 / 赞许地跺了跺蹄子 | 跺 is for feet (跺脚). For a horse, 刨蹄 or 踏蹄 is more usual. |
| scenes.yaml | glossary 压帖 *yātiě* | 帖 meaning a pasted sheet may be *tiē* |
| events.yaml | 蛇咬了一口，好几个人受了伤 | One bite, but several people are hurt |

Lines that looked doubtful at first but checked out:

- 即使公主很美，唐僧也不想结婚 (即使 conceding a fact) is fine. *Chinese: A Comprehensive Grammar* (Routledge), §22.3.5, pp. 338–339, gives 即使 with a realised situation.
- 七情迷 (spider demons) comes from no. 59 in the list, 七情迷没.
- 阿傩、伽叶 is the novel's own spelling.

## Gaps in the proofsheet

`cmd/proofsheet` leaves out three kinds of Chinese line. I checked all of them in the YAML instead:

- the `text:` lists of `scenes.yaml` (60 lines), because a sequence of plain strings is never collected
- the tile sentences of `grammar_gates.yaml` (145 sentences), for the same reason
- titles that mix Chinese with a longer English half, such as `满月抛江 Cast into the River`

The sheet also has no pinyin column. The episode lines show no English, because their key is `en`, not `english`.

## Sources

- The novel: Wikisource, 西遊記, chapters 8, 14, 19, 22, 27, 29, 34, 37, 46, 59, 99 and 100 (converted to simplified with OpenCC)
- Dictionaries: MDBG / CC-CEDICT (长虫, 行李, 漫长)
- Grammar: *Chinese: A Comprehensive Grammar* (Yip Po-Ching and Don Rimmington, Routledge), pp. 338–339. *A Practical Chinese Grammar for Foreigners* was opened but is a scanned PDF with no text layer.
- 敖烈: Q&A and encyclopedia pages, which agree the name isn't in the novel
