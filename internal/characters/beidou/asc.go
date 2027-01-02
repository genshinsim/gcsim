package beidou

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// A1 is not implemented:
// TODO: Counterattacking with Tidecaller at the precise moment when the character is hit grants the maximum DMG Bonus.

// Gain the following effects for 10s after unleashing Tidecaller with its maximum DMG Bonus:
// - DMG dealt by Normal and Charged Attacks is increased by 15%. ATK SPD of Normal and Charged Attacks is increased by 15%.
// TODO: - Greatly reduced delay before unleashing Charged Attacks.
func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}

	mDmg := make([]float64, attributes.EndStatType)
	mDmg[attributes.DmgP] = .15
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag("beidou-a4-dmg", 600),
		Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
			if atk.Info.AttackTag != attacks.AttackTagNormal && atk.Info.AttackTag != attacks.AttackTagExtra {
				return nil
			}
			return mDmg
		},
	})

	c.AddAtkSpdMod(character.AtkSpdMod{
		Base: modifier.NewBaseWithHitlag("beidou-a4-atkspd", 600),
		Amount: func(state action.AnimationState) float64 {
			switch state {
			case action.NormalAttackState, action.ChargeAttackState:
				return 0.15
			default:
				return 0
			}
		},
	})
}
