package mizuki

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1Key               = "mizuki-c1"
	c1Interval          = 3.5 * 60
	c1Duration          = 3 * 60
	c1Multiplier        = 11.0
	c1StellarMultiplier = 5.5
	c1Range             = 12
	c2Key               = "mizuki-c2"
	c2EMMultiplier      = 0.0004
	c2Interval          = 0.5 * 60
	c2ShredInterval     = 0.7 * 60
	c4EnergyGenerations = 4
	c4Key               = "mizuki-c4"
	c4Energy            = 5
	c6Key               = "mizuki-c6"
	c6CR                = 0.3
	c6CD                = 1.0
	c6StellarCR         = 0.1
	c6StellarCD         = 0.2
)

// When Yumemizuki Mizuki is in the Dreamdrifter state, she will continuously apply the "Twenty-Three Nights' Awaiting"
// effect to nearby opponents for 3s every 3.5s. When an opponent is affected by Anemo DMG-triggered Swirl reactions
// while the aforementioned effect is active, the effect will be canceled and this Swirl instance has its DMG against
// this opponent increased by 1100% of Mizuki's Elemental Mastery.
func (c *char) c1() {
	if c.Base.Cons < 1 {
		return
	}

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		atk := args[1].(*info.AttackEvent)
		if !ok {
			return
		}

		// Check if enemy has the debuff
		if !e.StatusIsActive(c1Key) {
			return
		}

		var additionalDmg float64

		// Only on swirls. The swirl source does not matter, it can be either mizuki or another anemo char.
		switch atk.Info.AttackTag {
		case attacks.AttackTagSwirlCryo,
			attacks.AttackTagSwirlElectro,
			attacks.AttackTagSwirlHydro,
			attacks.AttackTagSwirlPyro:
			additionalDmg = c1Multiplier * c.c1EM
		case attacks.AttackTagReactionStellarSwirl:
			if atk.Info.Element != attributes.Anemo {
				return
			}
			additionalDmg = c1StellarMultiplier * c.c1EM
		default:
			return
		}

		// do not proc on 0 DMG swirls (e.g. hydro AOE swirls or swirl ICD)
		if atk.Info.FlatDmg == 0 {
			return
		}

		c.Core.Log.NewEvent("mizuki c1 proc", glog.LogPreDamageMod, atk.Info.ActorIndex).
			Write("before", atk.Info.FlatDmg).
			Write("addition", additionalDmg).
			Write("final", atk.Info.FlatDmg+additionalDmg)

		atk.Info.FlatDmg += additionalDmg
		atk.Info.Abil += " (Mizuki C1)"

		// Cancel the effect
		e.DeleteStatus(c1Key)

		if c.isRadianceSSw() {
			c.c1StellarHit(e)
		} else {
			c.c1AnemoHit(e)
		}
	}, c1Key)
}

func (c *char) c1AnemoHit(e *enemy.Enemy) {
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Mizuki C1 (Anemo)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		UseEM:      true,
		Mult:       10,
	}

	ap := combat.NewSingleTargetHit(e.Key())

	c.Core.QueueAttack(ai, ap, 0, 0)
}

func (c *char) c1StellarHit(e *enemy.Enemy) {
	ai := info.AttackInfo{
		ActorIndex:       c.Index(),
		Abil:             "Mizuki C1" + stellarSwirlText,
		AttackTag:        attacks.AttackTagDirectStellarSwirl,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		Durability:       0,
		UseEM:            true,
		Mult:             4,
		IgnoreDefPercent: 1,
	}

	ap := combat.NewSingleTargetHit(e.Key())

	c.Core.QueueAttack(ai, ap, 0, 0)
}

func (c *char) c1Task(src, hitmark int) {
	if c.Base.Cons < 1 {
		return
	}

	c.QueueCharTask(func() {
		if c.cloudSrc != src {
			return
		}
		if !c.StatusIsActive(dreamDrifterStateKey) {
			return
		}

		c.c1EM = c.Stat(attributes.EM)
		area := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, c1Range)
		for _, target := range c.Core.Combat.EnemiesWithinArea(area, nil) {
			if e, ok := target.(*enemy.Enemy); ok {
				// is it even possible to verify if it is affected by hitlag?
				e.AddStatus(c1Key, c1Duration, true)
			}
		}
		c.c1Task(src, c1Interval)
	}, hitmark)
}

// When Yumemizuki Mizuki enters the Dreamdrifter state, every Elemental Mastery point she has will increase all nearby
// party members' Pyro, Hydro, Cryo, and Electro DMG Bonuses by 0.04% until the Dreamdrifter state ends.
func (c *char) c2() {
	if c.Base.Cons < 2 {
		return
	}

	c.c2Buff = make([]float64, attributes.EndStatType)
	c.c2UpdateTask()

	for _, char := range c.Core.Player.Chars() {
		if char.Index() == c.Index() {
			continue
		}
		// TODO: Test whether this is indeed a static buff once we have C2
		char.AddStatMod(character.StatMod{
			Base: modifier.NewBase(c2Key, -1),
			Amount: func() []float64 {
				if !c.StatusIsActive(dreamDrifterStateKey) {
					return nil
				}
				return c.c2Buff
			},
		})
	}
}

func (c *char) c2UpdateTask() {
	if c.Base.Cons < 2 {
		return
	}

	c.QueueCharTask(func() {
		dmgBonus := c.NonExtraStat(attributes.EM) * c2EMMultiplier
		c.c2Buff[attributes.PyroP] = dmgBonus
		c.c2Buff[attributes.HydroP] = dmgBonus
		c.c2Buff[attributes.ElectroP] = dmgBonus
		c.c2Buff[attributes.CryoP] = dmgBonus

		c.c2UpdateTask()
	}, c2Interval)
}

func (c *char) c2ShredTask(src int) {
	if c.Base.Cons < 2 {
		return
	}

	if !c.revelation {
		return
	}

	c.c2ShredTaskSrc = src
	c.c2ShredTaskUpdate(src)
}

func (c *char) c2ShredTaskUpdate(src int) {
	if c.Base.Cons < 2 {
		return
	}

	if !c.revelation {
		return
	}

	if src != c.c2ShredTaskSrc {
		return
	}

	if !c.StatusIsActive(dreamDrifterStateKey) {
		return
	}

	ae := combat.NewCircleHitOnTarget(c.Core.Combat.Player().Pos(), nil, 20)

	for _, t := range c.Core.Combat.EnemiesWithinArea(ae, nil) {
		e, ok := t.(*enemy.Enemy)
		if !ok {
			continue
		}

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("mizuki-c2-pyro", 1*60),
			Ele:   attributes.Pyro,
			Value: -0.2,
		})

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("mizuki-c2-hydro", 1*60),
			Ele:   attributes.Hydro,
			Value: -0.2,
		})

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("mizuki-c2-electro", 1*60),
			Ele:   attributes.Electro,
			Value: -0.2,
		})

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("mizuki-c2-cryo", 1*60),
			Ele:   attributes.Cryo,
			Value: -0.2,
		})

		e.AddResistMod(info.ResistMod{
			Base:  modifier.NewBaseWithHitlag("mizuki-c2-anemo", 1*60),
			Ele:   attributes.Anemo,
			Value: -0.2,
		})
	}

	c.QueueCharTask(func() {
		c.c2ShredTaskUpdate(src)
	}, c2ShredInterval)
}

// Picking up a Yumemi Style Special Snack from the Elemental Burst Anraku Secret Spring Therapy will both deal DMG
// and heal, and will restore 5 Energy to Yumemizuki Mizuki. Energy can be restored this way 4 times per Anraku
// Secret Spring Therapy duration.
func (c *char) c4() {
	if c.Base.Cons < 4 {
		return
	}

	if c.c4EnergyGenerationsRemaining > 0 {
		c.c4EnergyGenerationsRemaining--
		c.AddEnergy(c4Key, c4Energy)
	}
}

func (c *char) c4SnackSetup(dmg, heal *bool) {
	if c.Base.Cons < 4 {
		return
	}

	*dmg = true
	*heal = true
	if c.revelation {
		c.c4RevelationHeal()
	}
}

func (c *char) c4RevelationHeal() {
	char := c.lowestHPChar()
	if char == c.Index() {
		return
	}

	c.Core.Player.Heal(info.HealInfo{
		Caller:  c.Index(),
		Target:  char,
		Message: snackHealNameLowest,
		Src:     c.Stat(attributes.EM) * 2.66,
		Bonus:   c.Stat(attributes.Heal),
	})
}

// While Yumemizuki Mizuki is in the Dreamdrifter state, Swirl DMG dealt by nearby party members
// can score CRIT Hits, with CRIT Rate fixed at 30%, and CRIT DMG fixed at 100%. The CRIT Rate of
// any Stellar Swirl DMG dealt by these party members is also increased by 10%, while CRIT DMG is
// increased by 20%.

// Every point of Elemental Mastery Yumemizuki Mizuki has in excess of 500 increases her CRIT Rate
// by 0.04% and her CRIT DMG by 0.16%. Yumemizuki Mizuki's CRIT Rate and CRIT DMG can be increased
// by up to 20% and 80% in this way, respectively.
func (c *char) c6() {
	if c.Base.Cons < 6 {
		return
	}

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		_, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}

		ae := args[1].(*info.AttackEvent)

		// The effect is only when mizuki is in dreamDrifter state
		if !c.StatusIsActive(dreamDrifterStateKey) {
			return
		}

		// Only on swirls. The swirl source does not matter, it can be either mizuki or other anemo char.
		switch ae.Info.AttackTag {
		case attacks.AttackTagSwirlPyro,
			attacks.AttackTagSwirlCryo,
			attacks.AttackTagSwirlHydro,
			attacks.AttackTagSwirlElectro:

		default:
			return
		}
		// Crit rate/DMG is fixed to 30% CR and 100% CD
		ae.Snapshot.Stats[attributes.CR] = c6CR
		ae.Snapshot.Stats[attributes.CD] = c6CD
	}, c6Key)

	c.c6Buff = make([]float64, attributes.EndStatType)
	c.c6Buff[attributes.CR] = c6StellarCR
	c.c6Buff[attributes.CD] = c6StellarCD

	c.Core.Events.Subscribe(event.OnSpecialReactionAttack, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}

		if ae.Info.AttackTag != attacks.AttackTagReactionStellarSwirl {
			return
		}

		// The effect is only when mizuki is in dreamDrifter state
		if !c.StatusIsActive(dreamDrifterStateKey) {
			return
		}

		ae.Snapshot.Stats[attributes.CR] += c6StellarCR
		ae.Snapshot.Stats[attributes.CD] += c6StellarCD
	}, c6Key+"-stellarswirl")

	for _, char := range c.Core.Player.Chars() {
		char.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase(c6Key, -1),
			Amount: func(atk *info.AttackEvent, _ info.Target) []float64 {
				if atk.Info.AttackTag != attacks.AttackTagDirectStellarSwirl {
					return nil
				}
				return c.c6Buff
			},
		})
	}
}

func (c *char) c6RevelationInit() {
	if c.Base.Cons < 6 {
		return
	}

	if !c.revelation {
		return
	}

	c.c6revelationBuff = make([]float64, attributes.EndStatType)

	c.c6RevelationUpdate()

	c.AddStatMod(character.StatMod{
		Base:  modifier.NewBase("mizuki-c6-revelation", -1),
		Extra: true,
		Amount: func() []float64 {
			return c.c6revelationBuff
		},
	})
}

func (c *char) c6RevelationUpdate() {
	excessEM := c.NonExtraStat(attributes.EM) - 500
	excessEM = max(excessEM, 0)

	c.c6revelationBuff[attributes.CD] = max(excessEM*0.0016, 0.8)
	c.c6revelationBuff[attributes.CR] = max(excessEM*0.0004, 0.2)

	c.QueueCharTask(func() {
		c.c6RevelationUpdate()
	}, 0.5*60)
}
