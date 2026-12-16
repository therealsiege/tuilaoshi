package rpg

import "testing"

// A finishing blow bigger than the enemy's last HP counts only that HP as
// dealt and earned, as Finish's short blow does: the overkill used to pay
// XP, and the summary's damage dealt could pass the enemy's whole HP.
func TestAFinishingBlowEarnsOnlyTheHPItTakes(t *testing.T) {
	b := testBattle(testDeck())
	b.Enemy.HP = 7
	b.Question = &CombatQuestion{Category: "meaning", Damage: 100, Choices: []string{"a", "b"}, Correct: 0}
	xp, dealt := b.XPEarned, b.TotalDealt
	right, dmg := b.Answer(0)
	if !right || b.Enemy.HP != 0 {
		t.Fatalf("the blow: right %v, enemy HP %d", right, b.Enemy.HP)
	}
	if b.XPEarned-xp != 7 || b.TotalDealt-dealt != 7 {
		t.Errorf("a %d-damage blow on 7 HP earned %d XP and dealt %d; want 7 and 7", dmg, b.XPEarned-xp, b.TotalDealt-dealt)
	}
	if dmg < 7 || b.DamageDealt != dmg {
		t.Errorf("the hit itself is still shown: dmg %d, DamageDealt %d", dmg, b.DamageDealt)
	}
}
