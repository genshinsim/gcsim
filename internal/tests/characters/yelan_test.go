package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/yelan"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func TestYelanBurstTravelIsPerSim(t *testing.T) {
	custom, customHit := yelanCore(t)
	standard, standardHit := yelanCore(t)

	// both bursts are cast before either sim throws any dice
	execWhenReady(t, custom, action.ActionBurst, map[string]int{"travel": 50})
	execWhenReady(t, standard, action.ActionBurst, nil)

	for _, c := range []*core.Core{custom, standard} {
		execWhenReady(t, c, action.ActionAttack, nil)
		for range 100 {
			advanceCoreFrame(c)
		}
	}

	if *customHit == 0 || *standardHit == 0 {
		t.Fatalf("expected dice to hit in both sims, got frames %v and %v", *customHit, *standardHit)
	}
	// default travel is 20
	if diff := *customHit - *standardHit; diff != 30 {
		t.Errorf("expected travel=50 dice to land 30 frames after default travel dice, got %v", diff)
	}
}

// yelanCore returns a core with Yelan on field and the frame her first burst dice hits
func yelanCore(t *testing.T) (*core.Core, *int) {
	t.Helper()
	c, trg := makeCore(1)
	idx, err := c.AddChar(testhelper.DefaultProfile(keys.Yelan, testhelper.TestWeaponKey))
	if err != nil {
		t.Fatalf("error adding char: %v", err)
	}
	c.Player.SetActive(idx)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	hit := 0
	c.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		ae, ok := args[1].(*info.AttackEvent)
		if ok && ae.Info.Abil == "Exquisite Throw" && hit == 0 {
			hit = c.F
		}
	}, "yelan-dice-hit")
	return c, &hit
}

func execWhenReady(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	for range 200 {
		if !c.Player.CanQueueNextAction() {
			advanceCoreFrame(c)
			continue
		}
		err := c.Player.Exec(a, keys.Yelan, p)
		if err == nil {
			return
		}
		if !errors.Is(err, player.ErrActionNotReady) && !errors.Is(err, player.ErrPlayerNotReady) && !errors.Is(err, player.ErrActionNoOp) {
			t.Fatalf("unexpected error executing %v: %v", a, err)
		}
		advanceCoreFrame(c)
	}
	t.Fatalf("%v was not ready within 200 frames", a)
}
