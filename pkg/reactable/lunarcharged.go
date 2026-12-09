package reactable

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	LcKey              = "lunarcharged-cloud"
	LcExtraHitOverride = "lunarcrystallize-bonus-hit-chance"
	lcSrcKey           = "lunarcharged-cloud-src"
	lcIcdKey           = "lunarcharged-cloud-icd"
)

var lcContributorMult = []float64{0.6, 0.3, 0.05, 0.05}

func (r *Reactable) TryAddLC(a *info.AttackEvent) bool {
	if a.Info.Durability < info.ZeroDur {
		return false
	}
	// if there's still frozen left don't try to ec
	// game actively rejects lc reaction if frozen is present
	if r.GetAuraDurability(info.ReactionModKeyFrozen) > info.ZeroDur {
		return false
	}

	// adding lc or hydro just adds to durability
	switch a.Info.Element {
	case attributes.Hydro:
		// if there's no existing hydro or electro then do nothing
		if r.GetAuraDurability(info.ReactionModKeyElectro) < info.ZeroDur {
			return false
		}
		// add to hydro durability (can't add if the atk already reacted)
		// TODO: this shouldn't happen here
		if !a.Reacted {
			r.attachOrRefillNormalEle(info.ReactionModKeyHydro, a.Info.Durability, a.Info.ActorIndex)
		}
	case attributes.Electro:
		// if there's no existing hydro or electro then do nothing
		if r.GetAuraDurability(info.ReactionModKeyHydro) < info.ZeroDur {
			return false
		}
		// add to electro durability (can't add if the atk already reacted)
		if !a.Reacted {
			r.attachOrRefillNormalEle(info.ReactionModKeyElectro, a.Info.Durability, a.Info.ActorIndex)
		}
	default:
		return false
	}

	a.Reacted = true
	r.core.Events.Emit(event.OnLunarCharged, r.self, a)
	r.lcAtkOwner = a.Info.ActorIndex

	// if not LC cloud exists, create a new cloud and start ticking
	if r.core.Status.Duration(LcKey) == 0 {
		r.core.Flags.Custom[lcSrcKey] = float64(r.core.F)
		r.core.Tasks.Add(r.nextLCTick(r.core.F), 9)
	}
	// the LC cloud lasts 5.5s, or lifetime is extended to last another 5.5s
	r.core.Status.Add(LcKey, 5.5*60)
	return true
}

type lcContribution = struct {
	dmg          float64
	isCrit       bool
	charInd      int
	cr           float64
	cd           float64
	em           float64
	react        float64
	elev         float64
	baseDmgBonus float64
}

func (r *Reactable) DoLCAttack() {
	contrib := r.lcContributors()
	r.doSingleLCAttack(contrib, true)
	if chance, ok := r.core.Flags.Custom[LcExtraHitOverride]; ok && r.core.Rand.Float64() < chance {
		r.core.Tasks.Add(func() {
			r.doSingleLCAttack(contrib, false)
		}, 36)
	}
}

func (r *Reactable) lcContributors() [info.MaxChars]bool {
	contribMap := [info.MaxChars]bool{}
	for charInd := range r.core.Player.Chars() {
		if r.Durability[info.ReactionModKeyHydro][charInd] <= info.ZeroDur && r.Durability[info.ReactionModKeyElectro][charInd] <= info.ZeroDur {
			continue
		}
		contribMap[charInd] = true
	}
	return contribMap
}

func (r *Reactable) doSingleLCAttack(contribMap [info.MaxChars]bool, consumeAura bool) {
	ai := info.AttackInfo{
		DamageSrc:        r.self.Key(),
		Abil:             string(info.ReactionTypeLunarCharged),
		Mult:             1,
		AttackTag:        attacks.AttackTagReactionLunarCharge,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		IgnoreDefPercent: 1,
	}

	var cb info.AttackCBFunc
	if consumeAura {
		cb = r.reduceLCAuraCB
	}

	r.core.QueueSpecialReactionAttack(contribMap, r.self, ai, 0, 0, cb)
}

func (r *Reactable) reduceLCAuraCB(a info.AttackCB) {
	var existing []string
	if r.core.Flags.LogDebug {
		existing = r.ActiveAuraString()
	}

	r.reduceMod(info.ReactionModKeyElectro, 10)
	r.reduceMod(info.ReactionModKeyHydro, 10)

	if r.core.Flags.LogDebug {
		r.core.Log.NewEvent(
			"application",
			glog.LogElementEvent,
			a.AttackEvent.Info.ActorIndex,
		).
			Write("attack_tag", a.AttackEvent.Info.AttackTag).
			Write("applied_ele", string(info.ReactionTypeLunarCharged)).
			Write("abil", a.AttackEvent.Info.Abil).
			Write("target", r.self.Key()).
			Write("existing", existing).
			Write("after", r.ActiveAuraString())
	}
}

func (r *Reactable) nextLCTick(src int) func() {
	return func() {
		if r.core.Flags.Custom[lcSrcKey] != float64(src) {
			// tick src changed
			return
		}

		if r.core.Status.Duration(LcKey) == 0 {
			// lunarcharge cloud expired
			return
		}

		// check all enemies in area
		// TODO: should be save the area when the cloud is generated or update when the player moves?
		for _, e := range r.core.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(r.core.Combat.Player(), nil, 8), nil) {
			enemy, ok := e.(info.Reactable)
			if !ok {
				continue
			}
			if e.StatusIsActive(lcIcdKey) {
				continue
			}

			if enemy.GetAuraDurability(info.ReactionModKeyElectro) <= info.ZeroDur || enemy.GetAuraDurability(info.ReactionModKeyHydro) <= info.ZeroDur {
				continue
			}

			e.AddStatus(lcIcdKey, 2*60, true)

			enemy.DoLCAttack()
		}
		// queue up next tick
		r.core.Tasks.Add(r.nextLCTick(src), 6)
	}
}
