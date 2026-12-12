package reactable

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	StellarSwirlKey          = "stellar-swirl"
	sswStackKey              = StellarSwirlKey + "-stacks"
	sswMaxStacks             = 6
	sswContributionKey       = "stellar-swirl-contribution"
	sswOwnerKey              = "stellar-swirl-owner"
	RadianceSwirlKey         = "radiance-stellar-swirl"
	RadianceSwirlBonusDurKey = "radiance-stellar-swirl-bonus-dur"
)

func (r *Reactable) queueStellarSwirl(charIndex int, mod info.ReactionModKey) {
	bonusDur := int(r.core.Flags.Custom[RadianceSwirlBonusDurKey])
	for _, c := range r.core.Player.Chars() {
		c.RefreshOrAddStatus(RadianceSwirlKey, 8*60+bonusDur, false)
	}

	// stellar swirl triggers an aoe attack
	ai := info.AttackInfo{
		ActorIndex:       charIndex,
		DamageSrc:        r.self.Key(),
		Abil:             "Stellar Swirl",
		Mult:             0.75, // the swirl attack has 0.75x multiplier
		AttackTag:        attacks.AttackTagReactionStellarSwirl,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Anemo,
		IgnoreDefPercent: 1,
	}
	ap := combat.NewCircleHitOnTarget(r.self, nil, 5)

	var contribMap [info.MaxChars]bool

	contribMap[charIndex] = true
	for charInd, dur := range r.Durability[mod] {
		if dur <= info.ZeroDur {
			continue
		}
		contribMap[charInd] = true
	}

	for _, e := range r.core.Combat.Enemies() {
		if willHit, _ := e.AttackWillLand(ap); !willHit {
			continue
		}
		r.core.QueueSpecialReactionAttack(contribMap, e, ai, 3, 3)
	}

	r.addSSwContributor(contribMap)
	r.setSSwOwner(charIndex)

	r.addSSwStack()

	vortex := r.nearbySSwVortex()
	if vortex == nil {
		vortex = r.newStellarVortex()
	}

	if r.sswStacks() >= sswMaxStacks {
		vortex.Kill()
	}
}

func (r *Reactable) nearbySSwVortex() info.Gadget {
	for _, g := range r.core.Combat.Gadgets() {
		if g == nil {
			continue
		}
		if g.GadgetTyp() == info.GadgetTypStellarVortex {
			return g
		}
		// this is also considered a stellar swirl vortex
		if g.GadgetTyp() == info.GadgetTypWanderingVortex {
			return g
		}
	}
	return nil
}

func (r *Reactable) TryStellarSwirlCryo(a *info.AttackEvent) bool {
	return r.tryStellarSwirl(a, info.ReactionModKeyCryo)
}

func (r *Reactable) TryStellarSwirlFrozen(a *info.AttackEvent) bool {
	return r.tryStellarSwirl(a, info.ReactionModKeyFrozen)
}

func (r *Reactable) tryStellarSwirl(a *info.AttackEvent, mod info.ReactionModKey) bool {
	if a.Info.Durability < info.ZeroDur {
		return false
	}
	if r.GetAuraDurability(mod) < info.ZeroDur {
		return false
	}

	a.Reacted = true

	r.core.Events.Emit(event.OnStellarSwirl, r.self, a)

	r.queueStellarSwirl(a.Info.ActorIndex, mod)

	rd := r.reduce(mod.Element(), a.Info.Durability, 0.5)
	a.Info.Durability -= rd

	return true
}

func sswContributorKey(charInd int) string {
	return fmt.Sprintf("%v-%v", sswContributionKey, charInd)
}

func (r *Reactable) addSSwContributor(charMap [info.MaxChars]bool) {
	for charInd, contrib := range charMap {
		if !contrib {
			continue
		}
		r.core.Flags.Custom[sswContributorKey(charInd)] = 1
	}
}

func (r *Reactable) removeSSwContributors() {
	for charInd := range r.core.Player.Chars() {
		r.core.Flags.Custom[sswContributorKey(charInd)] = 0
	}
}

func (r *Reactable) sswContributors() [info.MaxChars]bool {
	var contributors [info.MaxChars]bool
	for _, char := range r.core.Player.Chars() {
		contributors[char.Index()] = r.core.Flags.Custom[sswContributorKey(char.Index())] == 1
	}
	return contributors
}

func (r *Reactable) addSSwStack() {
	r.core.Flags.Custom[sswStackKey] = min(r.core.Flags.Custom[sswStackKey]+1, sswMaxStacks)
}

func (r *Reactable) sswStacks() int {
	return min(int(r.core.Flags.Custom[sswStackKey]), sswMaxStacks)
}

func (r *Reactable) setSSwOwner(char int) {
	r.core.Flags.Custom[sswOwnerKey] = float64(char)
}

func (r *Reactable) sswOwner() int {
	return int(r.core.Flags.Custom[sswOwnerKey])
}
