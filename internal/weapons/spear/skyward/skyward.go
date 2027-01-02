package skyward

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

// Increases CRIT Rate by 8% and increases Normal ATK SPD by 12%. Additionally,
// Normal and Charged Attacks hits on opponents have a 50% chance to trigger a
// vacuum blade that deals 40% of ATK as DMG in a small AoE. This effect can
// occur no more than once every 2s.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	r := p.Refine

	// perm buff
	m := make([]float64, attributes.EndStatType)
	m[attributes.CR] = 0.06 + float64(r)*0.02
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("skyward spine", -1),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			return m
		},
	})
	char.AddAtkSpdMod(character.AtkSpdMod{
		Base: modifier.NewBase("skyward spine-atkspd", -1),
		Amount: func(state action.AnimationState) float64 {
			if state != action.NormalAttackState {
				return 0
			}
			return 0.12
		},
	})

	const icdKey = "skyward-spine-icd"
	atk := .25 + .15*float64(r)
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae := args[1].(*info.AttackEvent)
		// check if char is correct?
		if ae.Info.ActorIndex != char.Index() {
			return
		}
		if c.Player.Active() != char.Index() {
			return
		}
		if ae.Info.AttackTag != attacks.AttackTagNormal && ae.Info.AttackTag != attacks.AttackTagExtra {
			return
		}
		// check if cd is up
		if char.StatusIsActive(icdKey) {
			return
		}
		if c.Rand.Float64() > .5 {
			return
		}

		// add a new action that deals % dmg immediately
		ai := info.AttackInfo{
			ActorIndex: char.Index(),
			Abil:       "Skyward Spine Proc",
			AttackTag:  attacks.AttackTagWeaponSkill,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Physical,
			Durability: 100,
			Mult:       atk,
		}
		trg := args[0].(info.Target)
		c.QueueAttack(ai, combat.NewBoxHitOnTarget(trg, nil, 0.1, 0.1), 0, 1)

		// trigger cd
		char.AddStatus(icdKey, 120, true)
	}, fmt.Sprintf("skyward-spine-%v", char.Base.Key.String()))
	return w, nil
}
