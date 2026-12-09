package torrentsofspring

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	measureKey = "torrentsofspring-attendants-measure"
	measureDur = 15 * 60
)

type Weapon struct {
	Index int
	core  *core.Core
	char  *character.CharWrapper

	scBonus  float64
	enhanced bool
}

func (w *Weapon) SetIndex(idx int) { w.Index = idx }

// Attendant's Measure raises the Stellar-Conduct reaction DMG of whoever is on
// field, so every party member carries the mod and it answers only while that
// member is the active one.
//
// TODO: how the buff interacts with multiple holders is unknown; two holders
// currently stack.
func (w *Weapon) Init() error {
	for _, other := range w.core.Player.Chars() {
		idx := other.Index()
		other.AddReactBonusMod(character.ReactBonusMod{
			Base: modifier.NewBase("torrentsofspring-stellar-conduct", -1),
			Amount: func(ai info.AttackInfo) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct {
					return 0
				}
				if w.core.Player.Active() != idx || !w.char.StatusIsActive(measureKey) {
					return 0
				}
				if w.enhanced {
					return 2 * w.scBonus
				}
				return w.scBonus
			},
		})
	}
	return nil
}

// The equipping character's ATK is increased by 16/20/24/28/32%. When their
// Electro attacks hit opponents, they gain Attendant's Measure for 15s: the
// Stellar-Conduct reaction DMG dealt by the active character is increased by
// 20/25/30/35/40%. While it is active, the equipping character's hits that
// trigger Stellar-Conduct or deal Stellar-Conduct reaction DMG enhance it:
// another 16/20/24/28/32% ATK for the equipping character and another
// 20/25/30/35/40% Stellar-Conduct reaction DMG for the active character.
// Works off-field.
func NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error) {
	r := float64(p.Refine)
	w := &Weapon{
		core:    c,
		char:    char,
		scBonus: 0.15 + 0.05*r,
	}
	atk := 0.12 + 0.04*r

	m := make([]float64, attributes.EndStatType)
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("torrentsofspring-atk", -1),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			m[attributes.ATKP] = atk
			if w.enhanced && char.StatusIsActive(measureKey) {
				m[attributes.ATKP] = 2 * atk
			}
			return m
		},
	})

	enhance := func(src string) {
		if w.enhanced || !char.StatusIsActive(measureKey) {
			return
		}
		w.enhanced = true
		c.Log.NewEvent("torrentsofspring attendant's measure enhanced", glog.LogWeaponEvent, char.Index()).
			Write("by", src)
	}

	key := fmt.Sprintf("torrentsofspring-%v", char.Base.Key.String())
	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.ActorIndex != char.Index() {
			return
		}
		if ae.Info.Element == attributes.Electro {
			if !char.StatusIsActive(measureKey) {
				// A fresh measure starts unenhanced.
				w.enhanced = false
			}
			char.AddStatus(measureKey, measureDur, true)
		}
		// Granted first, so an Electro hit that deals Stellar-Conduct DMG both
		// grants and enhances the measure. The same holds for a hit that
		// triggers the reaction: OnStellarConduct fires after OnEnemyHit.
		if ae.Info.AttackTag == attacks.AttackTagDirectStellarConduct {
			enhance(ae.Info.Abil)
		}
	}, key)

	c.Events.Subscribe(event.OnStellarConduct, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}
		ae, ok := args[1].(*info.AttackEvent)
		if !ok || ae.Info.ActorIndex != char.Index() {
			return
		}
		enhance("stellar-conduct")
	}, key)

	return w, nil
}
