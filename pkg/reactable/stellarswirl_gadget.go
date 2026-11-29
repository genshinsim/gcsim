package reactable

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/gadget"
)

var (
	sswStackMult   = []float64{0, 2, 2, 3, 3, 3, 3}
	sswStackRadius = []float64{0, 6, 6, 8, 8, 8, 8}
)

const (
	sswDuration      = 181
	sswThinkInterval = 181
)

type StellarVortex struct {
	*gadget.Gadget
	r *Reactable
}

func (r *Reactable) newStellarVortex() *StellarVortex {
	p := &StellarVortex{r: r}

	p.Gadget = gadget.New(r.core, r.core.Combat.Player().Pos(), 1, info.GadgetTypStellarVortex)
	p.ThinkInterval = sswThinkInterval
	p.Duration = sswDuration
	p.OnKill = p.explode
	p.OnExpiry = p.explode
	r.core.Combat.AddGadget(p)
	r.core.Events.Emit(event.OnStellarVortex, p.Gadget)
	return p
}

func (p *StellarVortex) explode() {
	owner := p.r.sswOwner()
	contribMap := p.r.sswContributors()
	p.r.removeSSwContributors()
	stacks := p.r.sswStacks()

	ai := info.AttackInfo{
		ActorIndex:       owner,
		DamageSrc:        p.Key(),
		Mult:             sswStackMult[stacks],
		Abil:             "Stellar Swirl Detonation",
		AttackTag:        attacks.AttackTagReactionStellarSwirl,
		ICDTag:           attacks.ICDTagNone,
		ICDGroup:         attacks.ICDGroupDefault,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Cryo,
		Durability:       25,
		IgnoreDefPercent: 1,
	}

	ap := combat.NewCircleHitOnTarget(p, nil, sswStackRadius[stacks])

	for _, e := range p.r.core.Combat.Enemies() {
		if willHit, _ := e.AttackWillLand(ap); !willHit {
			continue
		}
		p.r.core.QueueSpecialReactionAttack(contribMap, e, ai, 0, 0)
	}

	p.r.core.Flags.Custom[sswStackKey] = 0

	p.r.core.Status.Add(player.StellarSwirlAirborneBuff, 5*60)

	p.Core.Events.Emit(event.OnStellarVortexDetonate, owner, &contribMap, &ap, p.Gadget)
}

func (p *StellarVortex) HandleAttack(atk *info.AttackEvent) float64 { return 0 }

func (p *StellarVortex) Tick() {
	p.Gadget.Tick()
}
