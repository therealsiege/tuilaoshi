package rpg

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/therealsiege/tuilaoshi/internal/fight"
	"github.com/therealsiege/tuilaoshi/internal/journey"
	rpgengine "github.com/therealsiege/tuilaoshi/internal/rpg"
	"github.com/therealsiege/tuilaoshi/internal/ui"
	"github.com/therealsiege/tuilaoshi/internal/wiki"
)

// A stage is a gauntlet: its soldiers one after another, then its demon.
// The player's HP carries from fight to fight, with a little rest between,
// and only beating the demon clears the stage. Losing restarts that fight.

// restShare is the share of max HP, in percent, regained between fights.
const restShare = fight.RestShare

// startGauntlet lines up the stage's soldiers and starts the first fight.
func (m *Model) startGauntlet() {
	m.gauntlet = fight.Gauntlet(m.stage.Number, m.difficulty, rand.New(rand.NewSource(time.Now().UnixNano())))
	m.foe = 0
	m.battle = m.stageBattle()
}

// stageBattle is the fight against the current foe of the stage.
func (m Model) stageBattle() *rpgengine.Battle {
	return fight.StageBattle(m.cards, *m.stage, m.gauntlet, m.foe, m.mastered)
}

// lastFoe reports whether this fight is the one that ends the battle: the
// stage's demon, or any practice battle.
func (m Model) lastFoe() bool { return m.stage == nil || m.foe >= len(m.gauntlet) }

// nextFoe moves on to the stage's next fight, carrying the player's HP.
func (m Model) nextFoe() Model {
	hp := m.battle.Player.HP
	m.foe++
	m.battle = m.stageBattle()
	m.applyAbilities(m.cleared)
	m.battle.Player.HP = fight.Rested(hp, m.battle.Player.MaxHP)
	m.setQuestionKinds()
	m.battle.Radicals = m.radicals
	m.state = stateIntro
	m.log = nil
	reviewed := m.reviewed
	m = m.startSession()
	// The foes share the stage's cards, copied when it began: a word one foe
	// rescheduled is built on, or after a miss left, as within a battle (#601).
	m.reviewed = reviewed
	return m
}

// onVictoryKey continues the gauntlet, or leaves once the stage is done.
func (m Model) onVictoryKey() (Model, tea.Cmd) {
	if m.lastFoe() {
		return m, ui.SwitchTo(ui.ViewMap)
	}
	return m.nextFoe(), nil
}

// renderGauntlet shows where this fight stands in the stage: the foes in
// order, the current one marked.
func (m Model) renderGauntlet() string {
	if m.stage == nil || len(m.gauntlet) == 0 {
		return ""
	}
	names := make([]string, 0, len(m.gauntlet)+1)
	for _, s := range m.gauntlet {
		names = append(names, s.Name)
	}
	names = append(names, m.stage.Opponent.Name)
	beaten := m.foe // fights won so far, counting this one once it is won
	if m.state == stateVictory {
		beaten++
	}
	for i := range names {
		switch {
		case i < beaten:
			names[i] = ui.MutedStyle.Render("✓ " + names[i])
		case i == m.foe:
			names[i] = ui.WarningStyle.Render("▶ " + names[i])
		default:
			names[i] = ui.MutedStyle.Render(names[i])
		}
	}
	return fmt.Sprintf("  %s %s\n", ui.MutedStyle.Render(fmt.Sprintf("Fight %d of %d:", m.foe+1, len(names))),
		strings.Join(names, ui.MutedStyle.Render(" → ")))
}

// renderEarned shows the coins this fight paid and the wallet after it.
func (m Model) renderEarned() string {
	if m.earned == (wiki.Wallet{}) && len(m.loot) == 0 && len(m.bonded) == 0 {
		return ""
	}
	got := fmt.Sprintf("+%d 铜钱", m.earned.Tongqian)
	if m.earned.Yuanbao > 0 {
		got += fmt.Sprintf("  +%d 元宝", m.earned.Yuanbao)
	}
	out := fmt.Sprintf("  %s   %s\n", ui.WarningStyle.Render(got),
		ui.MutedStyle.Render(fmt.Sprintf("purse: %d 铜钱 · %d 元宝", m.wallet.Tongqian, m.wallet.Yuanbao)))
	if len(m.bonded) > 0 {
		out += ui.ChineseStyle.Render("  Bond +1: "+strings.Join(m.bonded, " · ")) + "\n"
	}
	if len(m.loot) > 0 {
		var names []string
		for _, id := range m.loot {
			if mat := journey.MaterialByID(id); mat != nil {
				names = append(names, mat.Name+" "+mat.English)
			}
		}
		out += ui.SuccessStyle.Render("  Loot: "+strings.Join(names, " · ")) + ui.MutedStyle.Render("  (craft gear at the shrine)") + "\n"
	}
	return out
}

// nextFoeName is who the stage's next fight is against.
func (m Model) nextFoeName() string {
	if m.foe+1 < len(m.gauntlet) {
		return m.gauntlet[m.foe+1].Name
	}
	return m.stage.Opponent.Name
}

// foeKind says what kind of enemy this is, for the practice intro.
func (m Model) foeKind() string {
	if m.spirit != nil {
		return "A hidden spirit"
	}
	switch m.battle.Rank {
	case journey.RankMinion:
		return "A demon's underling"
	case journey.RankElite:
		return "A demon's lieutenant"
	case journey.RankCaptain:
		return "A demon captain"
	}
	return "A demon"
}
