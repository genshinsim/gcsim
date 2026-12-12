package nefer

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/core/stacks"
)

const (
	shadowDanceKey   = "nefer-shadow-dance"
	slitherKey       = "nefer-slither"
	seedWindowKey    = "nefer-seed-window"
	veilEMBuffKey    = "nefer-veil-em-buff"
	seedAbsorbRadius = 6
)

type char struct {
	*tmpl.Character
	veilTracker     *stacks.MultipleRefreshNoRemove
	maxVeilStacks   int
	phantasmCharges int
	a4BuffSrc       int
	a4BuffAmt       float64
	chargeRoute     chargeRouteState
}

type chargeRouteState struct {
	src                int
	slitherSrc         int
	releaseStartFrame  int
	phantasmStartFrame int
	phantasmEndFrame   int
}

func NewChar(s *core.Core, w *character.CharWrapper, _ info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5
	c.Moonsign = 1
	c.SetNumCharges(action.ActionSkill, 2)

	w.Character = &c
	return nil
}

func (c *char) Init() error {
	c.swapResetInit()
	c.lunarbloomInit()
	c.a1Init()
	c.a4Init()
	c.c2VeilStackInit()
	c.c4Init()
	c.c6Init()
	c.initVeilTracker()
	return nil
}

func (c *char) swapResetInit() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(args ...any) {
		prev := args[0].(int)
		if prev != c.Index() {
			return
		}
		c.clearPhantasmChargeLoop()
		c.DeleteStatus(shadowDanceKey)
		c.phantasmCharges = 0
	}, "nefer-swap-reset")
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	switch k {
	case info.AnimationYelanN0StartDelay:
		return 10
	default:
		return c.Character.AnimationStartDelay(k)
	}
}
