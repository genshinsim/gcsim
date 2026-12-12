package core

import (
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func (c *Core) QueueAttackWithSnap(
	a info.AttackInfo,
	s info.Snapshot,
	p info.AttackPattern,
	dmgDelay int,
	callbacks ...info.AttackCBFunc,
) {
	if dmgDelay < 0 {
		panic("dmgDelay cannot be less than 0")
	}
	ae := info.AttackEvent{
		Info:        a,
		Pattern:     p,
		Snapshot:    s,
		SourceFrame: c.F,
	}
	// add callbacks only if not nil
	for _, f := range callbacks {
		if f != nil {
			ae.Callbacks = append(ae.Callbacks, f)
		}
	}
	c.queueDmg(&ae, dmgDelay)
}

func (c *Core) QueueAttackEvent(ae *info.AttackEvent, dmgDelay int) {
	c.queueDmg(ae, dmgDelay)
}

func (c *Core) QueueAttack(
	a info.AttackInfo,
	p info.AttackPattern,
	snapshotDelay int,
	dmgDelay int,
	callbacks ...info.AttackCBFunc,
) {
	// panic if dmgDelay < snapshotDelay; this should not happen. if it happens then there's something wrong with the
	// character's code
	if dmgDelay < snapshotDelay {
		panic("dmgDelay cannot be less than snapshotDelay")
	}
	if dmgDelay < 0 {
		panic("dmgDelay cannot be less than 0")
	}
	// create attackevent
	ae := info.AttackEvent{
		Info:        a,
		Pattern:     p,
		SourceFrame: c.F,
	}
	// add callbacks only if not nil
	for _, f := range callbacks {
		if f != nil {
			ae.Callbacks = append(ae.Callbacks, f)
		}
	}

	switch {
	case snapshotDelay < 0:
		// snapshotDelay < 0 means we don't need a snapshot; optimization for reaction
		// damage essentially
		c.queueDmg(&ae, dmgDelay)
	case snapshotDelay == 0:
		c.generateSnapshot(&ae)
		c.queueDmg(&ae, dmgDelay)
	default:
		// use add task ctrl to queue; no need to track here
		c.Tasks.Add(func() {
			c.generateSnapshot(&ae)
			c.queueDmg(&ae, dmgDelay-snapshotDelay)
		}, snapshotDelay)
	}
}

// This code here should probably be handled in player not core
// since it's a convenience function wrapped around queuedamage
//
// does it make sense for core to have any knowledge of teams? probably not??
func (c *Core) generateSnapshot(a *info.AttackEvent) {
	a.Snapshot = c.Player.ByIndex(a.Info.ActorIndex).Snapshot(&a.Info)
}

func (c *Core) queueDmg(a *info.AttackEvent, delay int) {
	if delay == 0 {
		c.Combat.ApplyAttack(a)
		return
	}
	c.Tasks.Add(func() {
		c.Combat.ApplyAttack(a)
	}, delay)
}

// special reaction attacks

var specialReactContribMult = []float64{0.6, 0.3, 0.05, 0.05}

type specialReactionContrib = struct {
	dmg     float64
	isCrit  bool
	charInd int
	ae      info.AttackEvent
}

// Queues a special reaction attack with the given contributors. ai.Mult is
// used for any additional multipliers on top of the reaction multiplier
func (c *Core) QueueSpecialReactionAttack(contribMap [info.MaxChars]bool,
	target info.Target,
	ai info.AttackInfo,
	snapshotDelay int,
	dmgDelay int,
	callbacks ...info.AttackCBFunc,
) {
	applySnapshot := func() {
		snaps := [info.MaxChars]info.Snapshot{}
		aiSnap := ai
		for charInd, char := range c.Player.Chars() {
			if !contribMap[charInd] {
				continue
			}
			aiSnap.ActorIndex = charInd
			snaps[charInd] = char.Snapshot(&aiSnap)
		}
		delay := dmgDelay - snapshotDelay
		c.QueueSpecialReactionAttackWithSnap(contribMap, target, ai, snaps, delay, callbacks...)
	}
	switch {
	case snapshotDelay < 0:
		panic("snapshotDelay cannot be less than 0")
	case snapshotDelay > dmgDelay:
		panic("snapshotDelay cannot be greater than dmgDelay")
	case snapshotDelay == 0:
		applySnapshot()
	default:
		c.Tasks.Add(applySnapshot, snapshotDelay)
	}
}

// Queues a special reaction attack with the given contributors. ai.Mult is
// used for any additional multipliers on top of the reaction multiplier
func (c *Core) QueueSpecialReactionAttackWithSnap(contribMap [info.MaxChars]bool,
	target info.Target,
	ai info.AttackInfo,
	snaps [info.MaxChars]info.Snapshot,
	dmgDelay int,
	callbacks ...info.AttackCBFunc,
) {
	switch {
	case dmgDelay < 0:
		panic("dmgDelay cannot be less than 0")
	case dmgDelay == 0:
		c.applySpecialReactionAttackWithSnap(contribMap, target, &ai, snaps, callbacks...)
	default:
		c.Tasks.Add(func() {
			c.applySpecialReactionAttackWithSnap(contribMap, target, &ai, snaps, callbacks...)
		}, dmgDelay)
	}
}

func (c *Core) applySpecialReactionAttackWithSnap(contribMap [info.MaxChars]bool,
	target info.Target,
	ai *info.AttackInfo,
	snaps [info.MaxChars]info.Snapshot,
	callbacks ...info.AttackCBFunc,
) {
	contributions := []specialReactionContrib{}

	ap := combat.NewSingleTargetHit(target.Key())

	for charInd, char := range c.Player.Chars() {
		if !contribMap[charInd] {
			continue
		}
		aiContrib := *ai
		aiContrib.ActorIndex = charInd
		snap := snaps[charInd]

		ae := info.AttackEvent{
			Info:        aiContrib,
			Pattern:     ap,
			SourceFrame: c.F,
			Snapshot:    snap,
		}

		// Emit event so PreDamageMods can be applied to the individual contributions
		c.Events.Emit(event.OnSpecialReactionContrib, target, &ae)

		em := ae.Snapshot.Stats[attributes.EM]
		cr := ae.Snapshot.Stats[attributes.CR]
		cd := ae.Snapshot.Stats[attributes.CD]

		flatdmg := combat.CalcSpecialReactionDmg(char.Base.Level, char.ReactBonus(ae.Info), ae.Info, em) * ai.Mult
		isCrit := false

		if c.Rand.Float64() <= cr {
			flatdmg *= (1 + cd)
			isCrit = true
		}

		contributions = append(contributions, specialReactionContrib{flatdmg, isCrit, charInd, ae})
	}

	if len(contributions) == 0 {
		return
	}

	slices.SortStableFunc(contributions, func(i, j specialReactionContrib) int {
		diff := j.dmg - i.dmg
		switch {
		case diff < 0:
			return -1
		case diff > 0:
			return 1
		default:
			return 0
		}
	})

	for i := range contributions {
		contr := &contributions[i]
		c.Combat.Log.NewEvent(fmt.Sprint(ai.AttackTag, " contributor ", (i+1)), glog.LogElementEvent, contr.charInd).
			Write("target", target.Key()).
			Write("damage", &contr.dmg).
			Write("crit", &contr.isCrit).
			Write("mult", specialReactContribMult[i]).
			Write("contrib_map", contribMap).
			Write("cr", &contr.ae.Snapshot.Stats[attributes.CR]).
			Write("cd", &contr.ae.Snapshot.Stats[attributes.CD]).
			Write("em", &contr.ae.Snapshot.Stats[attributes.EM]).
			Write("base_damage_bonus", &contr.ae.Info.BaseDmgBonus).
			Write("react_bonus", c.Player.Chars()[contr.charInd].ReactBonus(contr.ae.Info)).
			Write("flat_dmg", &contr.ae.Info.FlatDmg).
			Write("elevation", &contr.ae.Info.Elevation)

		ai.FlatDmg += contr.dmg * specialReactContribMult[i]
	}

	snap := info.Snapshot{}
	if contributions[0].isCrit {
		snap.Stats[attributes.CR] = 1.0
	}

	c.QueueAttackWithSnap(
		*ai,
		snap,
		ap,
		0,
		callbacks...,
	)
}
