package silverlight

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	buffKey  = "silverlight-em"
	duration = 12 * 60
)

type Weapon struct {
	Index int
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }
func (w *Weapon) Init() error      { return nil }

// Increases Elemental Mastery by 52/65/78/91/104 for 12s after Elemental
// Skill use. Max 2 stacks, and each stack's duration is independent of the
// others.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	w := &Weapon{}
	perStack := 39 + float64(p.Refine)*13

	// Each stack is its own status so they expire independently; a third
	// skill replaces the oldest one.
	stackKeys := []string{"silverlight-stack-1", "silverlight-stack-2"}
	next := 0

	m := make([]float64, attributes.EndStatType)
	c.Events.Subscribe(event.OnSkill, func(args ...any) {
		if c.Player.Active() != char.Index() {
			return
		}
		char.AddStatus(stackKeys[next], duration, true)
		next = (next + 1) % len(stackKeys)

		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(buffKey, duration),
			AffectedStat: attributes.EM,
			Amount: func() []float64 {
				count := 0
				for _, k := range stackKeys {
					if char.StatusIsActive(k) {
						count++
					}
				}
				m[attributes.EM] = perStack * float64(count)
				return m
			},
		})
	}, fmt.Sprintf("silverlight-%v", char.Base.Key.String()))

	return w, nil
}
