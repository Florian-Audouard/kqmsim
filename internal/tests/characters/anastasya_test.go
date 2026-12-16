package characters

import (
	"errors"
	"testing"

	_ "github.com/genshinsim/gcsim/internal/characters/anastasya"
	_ "github.com/genshinsim/gcsim/internal/characters/bennett"
	_ "github.com/genshinsim/gcsim/internal/characters/xiangling"
	_ "github.com/genshinsim/gcsim/internal/characters/xingqiu"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/testhelper"
)

func anastasyaHonorCore(t *testing.T) *core.Core {
	t.Helper()
	c, trg := makeCore(1)
	for _, k := range []keys.Char{keys.Anastasya, keys.Xingqiu, keys.Bennett, keys.Xiangling} {
		if _, err := c.AddChar(testhelper.DefaultProfile(k, testhelper.TestWeaponKey)); err != nil {
			t.Fatalf("error adding char: %v", err)
		}
	}
	c.Player.SetActive(0)
	if err := c.Init(); err != nil {
		t.Fatalf("error initializing core: %v", err)
	}
	c.Combat.DefaultTarget = trg[0].Key()
	c.QueueParticle("system", 1000, attributes.NoElement, 0)
	advanceCoreFrame(c)

	anastasyaExec(t, c, action.ActionSkill, map[string]int{"hold": 1})
	anastasyaExec(t, c, action.ActionBurst, nil)
	// wait for the seal to land
	for range 120 {
		advanceCoreFrame(c)
	}
	return c
}

// anastasyaExec retries the action until it is accepted, failing past the deadline.
func anastasyaExec(t *testing.T, c *core.Core, a action.Action, p map[string]int) {
	t.Helper()
	if p == nil {
		p = map[string]int{}
	}
	for deadline := c.F + 600; c.F < deadline; {
		err := c.Player.Exec(a, keys.Anastasya, p)
		switch {
		case err == nil:
			for !c.Player.CanQueueNextAction() {
				advanceCoreFrame(c)
			}
			return
		case errors.Is(err, player.ErrActionNotReady) || errors.Is(err, player.ErrPlayerNotReady) || errors.Is(err, player.ErrActionNoOp):
			advanceCoreFrame(c)
		default:
			t.Fatalf("unexpected error on %v: %v", a, err)
		}
	}
	t.Fatalf("%v %v not accepted within 600 frames (f=%v)", a, p, c.F)
}

func sealedSlots(c *core.Core) []bool {
	var out []bool
	for _, char := range c.Player.Chars() {
		out = append(out, char.Sealed)
	}
	return out
}

// A plain E in Honor, with teammates still sealed, casts Doom on the first
// sealed teammate in party order instead of waiting on the skill cooldown.
func TestAnastasyaPlainSkillUnseals(t *testing.T) {
	c := anastasyaHonorCore(t)
	s := sealedSlots(c)
	if !s[1] || !s[2] || !s[3] {
		t.Fatalf("expected teammates sealed after Honor burst, got %v", s)
	}

	// charge the unseal gauge: the hold E put the skill on a 15s cooldown
	for range 2 {
		for range 3 {
			anastasyaExec(t, c, action.ActionAttack, nil)
		}
	}
	for want := 1; want <= 3; want++ {
		anastasyaExec(t, c, action.ActionSkill, nil)
		s = sealedSlots(c)
		for i := 1; i <= 3; i++ {
			if s[i] != (i > want) {
				t.Fatalf("after plain E #%v expected slots 2..%v unsealed, got %v", want, want+1, s)
			}
		}
	}
	if c.F >= 15*60+200 {
		t.Errorf("plain E waited on the skill cooldown (f=%v)", c.F)
	}

	// nobody sealed: a plain E is the normal skill again, still on cooldown
	if ok, _ := c.Player.ByIndex(0).ActionReady(action.ActionSkill, map[string]int{}); ok {
		t.Errorf("plain E should be on cooldown once nobody is sealed")
	}
}

// An explicit unseal target still wins over party order.
func TestAnastasyaExplicitUnsealWins(t *testing.T) {
	c := anastasyaHonorCore(t)
	for range 6 {
		anastasyaExec(t, c, action.ActionAttack, nil)
	}
	anastasyaExec(t, c, action.ActionSkill, map[string]int{"unseal": 4})
	s := sealedSlots(c)
	if !s[1] || !s[2] || s[3] {
		t.Fatalf("expected only slot 4 unsealed, got %v", s)
	}
}
