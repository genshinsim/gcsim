package linnea

import (
	// "fmt"
	"errors"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	// "github.com/genshinsim/gcsim/pkg/core/attacks"
	// "github.com/genshinsim/gcsim/pkg/core/attributes"
	// "github.com/genshinsim/gcsim/pkg/core/combat"
	// "github.com/genshinsim/gcsim/pkg/core/info"
)

var aimedFrames [][]int

var aimedHitmarks = []int{0, 0} // TODO: implement frames

func init() {
	aimedFrames = make([][]int, 2)

	// Aimed Shot
	aimedFrames[0] = frames.InitAbilSlice(0) // TODO: implement frames
	aimedFrames[0][action.ActionDash] = aimedHitmarks[0]
	aimedFrames[0][action.ActionJump] = aimedHitmarks[0]

	// Fully-Charged Aimed Shot
	aimedFrames[1] = frames.InitAbilSlice(0) // TODO: implement frames
	aimedFrames[1][action.ActionDash] = aimedHitmarks[1]
	aimedFrames[1][action.ActionJump] = aimedHitmarks[1]
}

// Aimed charge attack damage queue generator
func (c *char) Aimed(p map[string]int) (action.Info, error) {
	// TODO: implement frames
	return action.Info{}, errors.New("linnea action aimed not implemented")

	// hold, ok := p["hgold"]
	// if !ok {
	// 	hold = attacks.AimParamLv1
	// }
	// switch hold {
	// case attacks.AimParamPhys:
	// case attacks.AimParamLv1:
	// default:
	// 	return action.Info{}, fmt.Errorf("invalid hold param supplied, got %v", hold)
	// }
	// travel, ok := p["travel"]
	// if !ok {
	// 	travel = 10
	// }
	// weakspot := p["weakspot"]
	//
	// ai := info.AttackInfo{
	// 	ActorIndex:           c.Index(),
	// 	Abil:                 "Fully-Charged Aimed Shot",
	// 	AttackTag:            attacks.AttackTagExtra,
	// 	ICDTag:               attacks.ICDTagNone,
	// 	ICDGroup:             attacks.ICDGroupDefault,
	// 	StrikeType:           attacks.StrikeTypePierce,
	// 	Element:              attributes.Geo,
	// 	Durability:           25,
	// 	Mult:                 fullaim[c.TalentLvlAttack()],
	// 	HitWeakPoint:         weakspot == 1,
	// 	HitlagHaltFrames:     .12 * 60,
	// 	HitlagFactor:         0.01,
	// 	HitlagOnHeadshotOnly: true,
	// 	IsDeployable:         true,
	// }
	// if hold < attacks.AimParamLv1 {
	// 	ai.Abil = "Aimed Shot"
	// 	ai.Element = attributes.Physical
	// 	ai.Mult = aim[c.TalentLvlAttack()]
	// }
	//
	// c.Core.QueueAttack(
	// 	ai,
	// 	combat.NewBoxHit(
	// 		c.Core.Combat.Player(),
	// 		c.Core.Combat.PrimaryTarget(),
	// 		info.Point{Y: -0.5},
	// 		0.1,
	// 		1,
	// 	),
	// 	aimedHitmarks[hold],
	// 	aimedHitmarks[hold]+travel,
	// )
	//
	// return action.Info{
	// 	Frames:          frames.NewAbilFunc(aimedFrames[hold]),
	// 	AnimationLength: aimedFrames[hold][action.InvalidAction],
	// 	CanQueueAfter:   aimedHitmarks[hold],
	// 	State:           action.AimState,
	// }, nil
}
