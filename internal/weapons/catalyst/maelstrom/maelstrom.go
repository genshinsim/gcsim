package maelstrom

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	bonus    = 1.75
	buffKey  = "maelstrom-buff"
	bonusKey = "maelstrom-bonus"
)

type Weapon struct {
	Index  int
	core   *core.Core
	char   *character.CharWrapper
	refine int
	stacks int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error {
	mAtkp := make([]float64, attributes.EndStatType)
	atkPScaling := (0.003 + float64(w.refine)*0.001) / 1000
	maxAtkpPerStack := 0.06 + float64(w.refine)*0.02

	// TODO: how does multiple wielders work>
	for _, ch := range w.core.Player.Chars() {
		ch.AddStatMod(character.StatMod{
			Base:         modifier.NewBase("maelstrom-atkp-bonus", -1),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				if w.core.Player.Active() != ch.Index() {
					return nil
				}

				if !w.char.StatusIsActive(buffKey) {
					return nil
				}

				scalingHp := max(w.char.MaxHP()-40000, 0)

				atkp := min(atkPScaling*scalingHp, maxAtkpPerStack) * float64(w.stacks)
				if w.char.StatusIsActive(bonusKey) {
					atkp *= bonus
				}
				mAtkp[attributes.ATKP] = atkp
				return mAtkp
			},
		})
	}
	return nil
}

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{
		core:   c,
		char:   char,
		refine: p.Refine,
	}
	r := p.Refine

	mheal := make([]float64, attributes.EndStatType)
	mheal[attributes.Heal] = 0.03 + float64(r)*0.01

	mHpp := make([]float64, attributes.EndStatType)
	mHppBuff := 0.03 + float64(r)*0.01

	char.AddStatMod(character.StatMod{
		Base: modifier.NewBase("maelstrom-heal-bonus", -1),
		Amount: func() []float64 {
			return mheal
		},
	})

	w.stacks = 0

	c.Events.Subscribe(event.OnHeal, func(args ...any) {
		src := args[0].(*info.HealInfo)

		if src.Caller != char.Index() {
			return
		}

		if !char.StatModIsActive(buffKey) {
			w.stacks = 0
		}

		if w.stacks < 3 {
			w.stacks++
		}

		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(buffKey, 10*60),
			AffectedStat: attributes.HPP,
			Amount: func() []float64 {
				if char.StatusIsActive(bonusKey) {
					mHpp[attributes.HPP] = mHppBuff * bonus * float64(w.stacks)
				} else {
					mHpp[attributes.HPP] = mHppBuff * float64(w.stacks)
				}
				return mHpp
			},
		})
	}, "maelstrom-heal-"+char.Base.Key.String())

	hook := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		char.AddStatus(bonusKey, 5*60, true)
	}
	c.Events.Subscribe(event.OnFrozen, hook, "maelstrom-bonus-hook-"+char.Base.Key.String())
	c.Events.Subscribe(event.OnStellarSwirl, hook, "maelstrom-bonus-hook-"+char.Base.Key.String())

	return w, nil
}
