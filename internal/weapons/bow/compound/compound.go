package compound

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

/*
* Normal Attack and Charged Attack hits increase ATK by 4/5/6/7/8% and Normal ATK SPD by
* 1.2/1.5/1.8/2.1/2.4% for 6s. Max 4 stacks. Can only occur once every 0.3s.
 */
type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine

	m := make([]float64, attributes.EndStatType)

	incAtk := .03 + float64(r)*0.01
	incSpd := 0.009 + float64(r)*0.003

	stacks := 0
	maxStacks := 4
	const stackKey = "compoundbow-stacks"
	stackDuration := 360 // frames = 6s * 60 fps
	const icdKey = "compoundbow-icd"

	cd := 18 // frames = 0.3s * 60fps

	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		atk := args[1].(*info.AttackEvent)

		// Attack belongs to the equipped character
		if atk.Info.ActorIndex != char.Index() {
			return
		}

		// Active character has weapon equipped
		if c.Player.Active() != char.Index() {
			return
		}

		// Only apply on normal or charged attacks
		if (atk.Info.AttackTag != attacks.AttackTagNormal) && (atk.Info.AttackTag != attacks.AttackTagExtra) {
			return
		}

		// Check if cd is up
		if char.StatusIsActive(icdKey) {
			return
		}

		// Reset stacks if they've expired
		if !char.StatusIsActive(stackKey) {
			stacks = 0
		}

		// Checks done, proc weapon passive
		// Increment stack count
		if stacks < maxStacks {
			stacks++
		}

		// trigger cd
		char.AddStatus(icdKey, cd, true)
		char.AddStatus(stackKey, stackDuration, true)

		// buff lasts 6 * 60 = 360 frames
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("compoundbow", stackDuration),
			AffectedStat: attributes.NoStat,
			Amount: func() []float64 {
				m[attributes.ATKP] = incAtk * float64(stacks)
				return m
			},
		})
		char.AddAtkSpdMod(character.AtkSpdMod{
			Base: modifier.NewBaseWithHitlag("compoundbow-atkspd", stackDuration),
			Amount: func(state action.AnimationState) float64 {
				if state != action.NormalAttackState {
					return 0
				}
				return incSpd * float64(stacks)
			},
		})
	}, fmt.Sprintf("compoundbow-%v", char.Base.Key.String()))

	return w, nil
}
