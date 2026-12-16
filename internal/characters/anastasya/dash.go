package anastasya

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
)

const (
	skillDashLength = 14
	// measured in game: a click 14 f after the dash is dropped, 16 f lands, 15 f half the time
	skillDashToAttack = 15
)

func (c *char) Dash(p map[string]int) (action.Info, error) {
	if !c.StatusIsActive(skillHoldKey) {
		return c.Character.Dash(p)
	}

	// Execute dash CD logic
	c.ApplyDashCD()

	// consume stamina at end of the dash
	c.Core.Tasks.Add(func() {
		req := c.Core.Player.AbilStamCost(c.Index(), action.ActionDash, p)
		c.Core.Player.UseStam(req, action.ActionDash)
	}, skillDashLength)

	dashJumpLength := c.DashToJumpLength()
	return action.Info{
		Frames: func(a action.Action) int {
			switch a {
			case action.ActionJump:
				return dashJumpLength
			case action.ActionAttack:
				return skillDashToAttack
			default:
				return skillDashLength
			}
		},
		AnimationLength: skillDashLength,
		CanQueueAfter:   dashJumpLength,
		State:           action.DashState,
	}, nil
}
