package rpg

// The turn's end, shared by the Mac's battle screen and the phone: after
// an answer the battle is settled when one side is down, and a burning
// enemy's question answers itself wrong when its time runs out.

// Settle ends the battle when one side is down, setting its state to
// victory or defeat, and reports whether it did. Otherwise the battle
// goes on, and the caller asks the next question.
func (b *Battle) Settle() bool {
	switch {
	case !b.IsOver():
		return false
	case b.PlayerWon():
		b.State = BattleVictory
	default:
		b.State = BattleDefeat
	}
	return true
}

// TimeOut answers the question wrong because its time ran out, and
// returns the damage taken.
func (b *Battle) TimeOut() int {
	q := b.Question
	if q == nil {
		return 0
	}
	var dmg int
	if len(q.Choices) > 1 {
		_, dmg = b.Answer((q.Correct + 1) % len(q.Choices))
	} else {
		_, dmg = b.AnswerText("")
	}
	return dmg
}

// Finish answers a question that ends the battle when right, as a boss's
// grammar phase does: a right answer is the finishing blow, taking the
// enemy's last HP; a wrong one lets the enemy strike as any miss does.
func (b *Battle) Finish(right bool) (correct bool, dmg int) {
	if b.Question == nil {
		return false, 0
	}
	hp := b.Enemy.HP
	correct, dmg = b.resolve(right)
	if correct && dmg < hp {
		b.TotalDealt += hp - dmg
		b.XPEarned += hp - dmg
		b.Enemy.HP, b.DamageDealt, dmg = 0, hp, hp
	}
	return correct, dmg
}
