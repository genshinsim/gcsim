package breezebornerefrain

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	erBufffKey  = "breezeborne-refrain-er"
	buffKey     = "breezeborne-stellar"
	statusKey   = "thus-lied-the-viper"
	stackICDKey = "breezeborne-icd"
)

type Weapon struct {
	Index        int
	core         *core.Core
	char         *character.CharWrapper
	stellarBuff  float64
	stackCounter int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error {
	// TODO: how does this work with multiple holders that are different refine levels?
	for _, ch := range w.core.Player.Chars() {
		ch.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase(buffKey, -1),
			Amount: func(ai info.AttackInfo) float64 {
				if !w.char.StatusIsActive(statusKey) {
					return 0
				}
				switch ai.AttackTag {
				case
					attacks.AttackTagDirectStellarConduct,
					attacks.AttackTagDirectStellarSwirl,
					attacks.AttackTagReactionStellarSwirl:
					return w.stellarBuff
				default:
					return 0
				}
			},
		})
	}
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{core: c, char: char}
	r := p.Refine

	erBuff := make([]float64, attributes.EndStatType)
	erBuff[attributes.ER] = 0.15 + float64(r)*0.05

	w.stellarBuff = 0.18 + 0.06*float64(r)

	char.AddStatMod(character.StatMod{
		Base: modifier.NewBase(erBufffKey, -1),
		Amount: func() []float64 {
			return erBuff
		},
	})

	onSkillOrBurstHit := func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}

		if atk.Info.ActorIndex != char.Index() {
			return
		}

		switch atk.Info.AttackTag {
		case attacks.AttackTagElementalArt:
		case attacks.AttackTagElementalArtHold:
		case attacks.AttackTagElementalBurst:
		default:
			return
		}

		if char.StatusIsActive(statusKey) {
			return
		}

		if char.StatusIsActive(stackICDKey) {
			return
		}

		w.stackCounter++
		char.AddStatus(stackICDKey, 2, true)

		if w.stackCounter < 3 {
			return
		}

		w.stackCounter = 0
		char.AddStatus(statusKey, 12*60, true)
	}

	c.Events.Subscribe(event.OnEnemyHit, onSkillOrBurstHit, "breezeborne-refrain-on-hit-"+char.Base.Key.String())

	return w, nil
}
