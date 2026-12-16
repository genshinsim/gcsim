package escoffier

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Dur          = 15 * 60
	c1Key          = "escoffier-c1"
	c2Key          = "escoffier-c2"
	c2Per          = 2.4
	c2Dur          = 15 * 60
	c4Extra        = 6
	c4ExtraScaling = 1
	c4Limit        = 7
	c4Key          = "escoffier-c4"
	c4Regen        = 2.0
	c6Key          = "escoffier-c6"
	c6Limit        = 6
	c6Scaling      = 5
	c6ICD          = 0.5 * 60
	c6ICDKey       = "escoffier-c6-icd"
)

func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	if c.Base.Ascension < 4 {
		return
	}
	c.c1Active = false
	for _, char := range c.Core.Player.Chars() {
		switch char.Base.Element {
		case attributes.Cryo, attributes.Hydro:
		default:
			return
		}
	}
	c.c1Active = true
	c.c1Buff = make([]float64, attributes.EndStatType)
	c.c1Buff[attributes.CD] = 0.60

	c.Core.Events.Subscribe(event.OnSpecialReactionContrib, func(args ...any) {
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}

		if !atk.Info.AttackTag.IsStellarReact() {
			return
		}

		char := c.Core.Player.Chars()[atk.Info.ActorIndex]

		if !char.StatModIsActive(c1Key) {
			return
		}

		atk.Snapshot.Stats[attributes.CD] += c.c1Buff[attributes.CD]
	}, "escoffier-c1-on-stellar")
}

func (c *char) c1() {
	if c.Base.Cons < 1 {
		return
	}
	if c.Base.Ascension < 4 {
		return
	}
	if !c.c1Active {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		// TODO: check if this buff is affected by hitlag on characters or hitlag on escoffier
		// Currently assuming affected by hitlag on characters
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag(c1Key, c1Dur),
			Amount: func(ae *info.AttackEvent, _ info.Target) []float64 {
				if ae.Info.Element != attributes.Cryo {
					return nil
				}
				return c.c1Buff
			},
		})
	}
}

func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if c.Index() == atk.Info.ActorIndex {
			return
		}
		if c.Core.Player.Active() != atk.Info.ActorIndex {
			return
		}
		if !c.StatusIsActive(c2Key) {
			return
		}
		if c.c2Count <= 0 {
			return
		}
		if atk.Info.Element != attributes.Cryo {
			return
		}

		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal:
		case attacks.AttackTagExtra:
		case attacks.AttackTagPlunge:
		case attacks.AttackTagElementalArt:
		case attacks.AttackTagElementalArtHold:
		case attacks.AttackTagElementalBurst:
		default:
			return
		}

		amt := c.TotalAtk() * c2Per
		c.c2Count--
		if c.Core.Flags.LogDebug {
			c.Core.Log.NewEvent("Escoffier C2 proc dmg add", glog.LogPreDamageMod, atk.Info.ActorIndex).
				Write("before", atk.Info.FlatDmg).
				Write("addition", amt).
				Write("Cold Dishes left", c.c2Count)
		}
		atk.Info.FlatDmg += amt
	}, c2Key+"-on-dmg")
}

func (c *char) c2() {
	if c.Base.Cons < 2 {
		return
	}
	c.AddStatus(c2Key, c2Dur, true)
	c.c2Count = 5
}

func (c *char) c4ExtraCount() int {
	if c.Base.Cons < 4 {
		return 0
	}
	if c.Base.Ascension < 1 {
		return 0
	}
	c.c4Count = c4Limit
	return c4Extra
}

func (c *char) c4ExtraHeal() float64 {
	if c.Base.Cons < 4 {
		return 0
	}
	if c.Base.Ascension < 1 {
		return 0
	}
	if c.c4Count <= 0 {
		return 0
	}

	if c.Core.Rand.Float64() > c.Stat(attributes.CR) {
		return 0
	}
	c.AddEnergy(c4Key, c4Regen)
	c.c4Count--

	return c4ExtraScaling
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if c.Core.Player.Active() != atk.Info.ActorIndex {
			return
		}
		switch atk.Info.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
		default:
			return
		}
		if !c.StatusIsActive(skillKey) {
			return
		}
		if c.c6Count <= 0 {
			return
		}
		if c.StatusIsActive(c6ICDKey) {
			return
		}

		c.AddStatus(c6ICDKey, c6ICD, true)
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Special-Grade Frozen Parfait (C6)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupEscoffierSkill,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       c6Scaling,
		}
		// trigger damage
		c.Core.QueueAttack(ai, combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 4), 0, c.skillTravel, c.makeA4CB())

		c.c6Count--
	}, c6Key+"-on-nacp")
}

func (c *char) c6() {
	if c.Base.Cons < 6 {
		return
	}
	c.c6Count = c6Limit
}
