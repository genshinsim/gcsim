package xiao

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/player"
)

var burstJumpFrames []int

func init() {
	burstJumpFrames = frames.InitAbilSlice(58)
	burstJumpFrames[action.ActionHighPlunge] = 6
	burstJumpFrames[action.ActionLowPlunge] = 5
}

func (c *char) Jump(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(burstBuffKey) && !c.StatusIsActive(player.XianyunAirborneBuff) {
		c.burstJump = true
		return action.Info{
			Frames:          frames.NewAbilFunc(burstJumpFrames),
			AnimationLength: burstJumpFrames[action.InvalidAction],
			CanQueueAfter:   burstJumpFrames[action.ActionLowPlunge], // earliest cancel
			State:           action.JumpState,
			OnRemoved: func(next action.AnimationState) {
				if next != action.JumpState {
					c.burstJump = false
				}
			},
		}, nil
	}
	c.burstJump = false
	return c.Character.Jump(p)
}
