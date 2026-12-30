package flins

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	attackFrames          [][]int
	attackHitmarks        = [][]int{{11}, {11}, {16}, {20, 20 + 9}, {29}}
	attackHitlagHaltFrame = [][]float64{{0.02}, {0.02}, {0.03}, {0.00, 0.00}, {0.06}}
	attackDefHalt         = [][]bool{{true}, {true}, {true}, {false, false}, {true}}
	attackHitboxes        = [][][]float64{{{1.3, 3.2}}, {{2, 3.8}}, {{2.8}}, {{2.8}, {2.8}}, {{2.8}}}
	attackOffsets         = [][][]float64{{{0, -0.5}}, {{0.3, -1.6}}, {{0, 0.8}}, {{0, 1.2}, {0, 1.2}}, {{0, 0.6}}}
)

const normalHitNum = 5

func init() {
	attackFrames = make([][]int, normalHitNum)

	attackFrames[0] = frames.InitNormalCancelSlice(attackHitmarks[0][0], 31)
	attackFrames[0][action.ActionAttack] = 14
	attackFrames[0][action.ActionCharge] = 25

	attackFrames[1] = frames.InitNormalCancelSlice(attackHitmarks[1][0], 31)
	attackFrames[1][action.ActionAttack] = 16
	attackFrames[1][action.ActionCharge] = 27

	attackFrames[2] = frames.InitNormalCancelSlice(attackHitmarks[2][0], 45)
	attackFrames[2][action.ActionAttack] = 23
	attackFrames[2][action.ActionCharge] = 25

	attackFrames[3] = frames.InitNormalCancelSlice(attackHitmarks[3][1], 67)
	attackFrames[3][action.ActionAttack] = 39
	attackFrames[3][action.ActionCharge] = 40

	attackFrames[4] = frames.InitNormalCancelSlice(attackHitmarks[4][0], 68)
	attackFrames[4][action.ActionAttack] = 58
}

// Normal attack damage queue generator
// relatively standard with no major differences versus other characters
func (c *char) Attack(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(skillKey) {
		return c.skillAttack()
	}
	for i, mult := range attack[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               mult[c.TalentLvlAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[c.NormalCounter][i] * 60,
			CanBeDefenseHalted: attackDefHalt[c.NormalCounter][i],
		}
		offsets := attackOffsets[c.NormalCounter][i]
		ap := combat.NewCircleHitOnTarget(
			c.Core.Combat.Player(),
			info.Point{X: offsets[0], Y: offsets[1]},
			attackHitboxes[c.NormalCounter][i][0],
		)
		if c.NormalCounter == 0 || c.NormalCounter == 1 {
			ai.StrikeType = attacks.StrikeTypeSpear
			ap = combat.NewBoxHitOnTarget(
				c.Core.Combat.Player(),
				info.Point{X: offsets[0], Y: offsets[1]},
				attackHitboxes[c.NormalCounter][i][0],
				attackHitboxes[c.NormalCounter][i][1],
			)
		}
		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0)
		}, attackHitmarks[c.NormalCounter][i])
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter][len(attackHitmarks[c.NormalCounter])-1],
		State:           action.NormalAttackState,
	}, nil
}

// Normal attack damage queue generator
// relatively standard with no major differences versus other characters
func (c *char) skillAttack() (action.Info, error) {
	for i, mult := range skillAttack[c.NormalCounter] {
		ai := info.AttackInfo{
			ActorIndex:         c.Index(),
			Abil:               fmt.Sprintf("Normal %v (Skill)", c.NormalCounter),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Electro,
			Durability:         25,
			Mult:               mult[c.TalentLvlSkill()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[c.NormalCounter][i] * 60,
			CanBeDefenseHalted: attackDefHalt[c.NormalCounter][i],
			IgnoreInfusion:     true,
		}

		offsets := attackOffsets[c.NormalCounter][i]
		ap := combat.NewCircleHitOnTarget(
			c.Core.Combat.Player(),
			info.Point{X: offsets[0], Y: offsets[1]},
			attackHitboxes[c.NormalCounter][i][0],
		)
		if c.NormalCounter == 0 || c.NormalCounter == 1 {
			ai.StrikeType = attacks.StrikeTypeSpear
			ap = combat.NewBoxHitOnTarget(
				c.Core.Combat.Player(),
				info.Point{X: offsets[0], Y: offsets[1]},
				attackHitboxes[c.NormalCounter][i][0],
				attackHitboxes[c.NormalCounter][i][1],
			)
		}

		c.QueueCharTask(func() {
			c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB, c.c2MakeAtkCB())
		}, attackHitmarks[c.NormalCounter][i])
	}

	defer c.AdvanceNormalIndex()

	return action.Info{
		Frames:          frames.NewAttackFunc(c.Character, attackFrames),
		AnimationLength: attackFrames[c.NormalCounter][action.InvalidAction],
		CanQueueAfter:   attackHitmarks[c.NormalCounter][len(attackHitmarks[c.NormalCounter])-1],
		State:           action.NormalAttackState,
	}, nil
}
