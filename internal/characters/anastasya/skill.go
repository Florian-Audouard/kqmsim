package anastasya

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	skillFrames     []int
	skillHoldFrames []int
)

const (
	skillTapKey         = "anastasya-skill-tap"
	skillHoldKey        = "anastasya-skill-hold"
	skillTapHitmark     = 17
	skillHoldHitmark    = 10
	skillFirstTickDelay = 139 - skillTapHitmark
	skillParticleICDKey = "anastasya-particle-icd"
)

func init() {
	skillFrames = frames.InitAbilSlice(35)
	skillHoldFrames = frames.InitAbilSlice(55)
}

func (c *char) Skill(p map[string]int) (action.Info, error) {
	if c.StatusIsActive(burstTriumphKey) {
		return c.skillTriumph()
	}

	unseal, ok := p["unseal"]
	if ok && 0 < unseal {
		return c.skillDoom(unseal)
	}

	if c.c6HonorReady {
		return c.c6Skill()
	}

	if p["hold"] <= 0 {
		if target, ok := c.plainUnsealTarget(); ok {
			return c.skillDoom(target)
		}
	}

	if p["hold"] > 0 {
		return c.skillHold(p)
	}
	return c.skillTap(p)
}

func (c *char) skillTap(_ map[string]int) (action.Info, error) {
	src := c.Core.F
	c.skillSrc = src

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Skill (Tap)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       skillTap[c.TalentLvlSkill()],
		}

		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)

		c.QueueCharTask(func() { c.skillTicker(src) }, skillFirstTickDelay)
	}, skillTapHitmark)

	c.AddStatus(skillTapKey, 20*60, true)

	c.SetCDWithDelay(action.ActionSkill, 15*60, 14)

	c.a1OnSkill()
	c.c2OnSkillLove()
	c.c6OnSkillLove()

	return action.Info{
		Frames:          frames.NewAbilFunc(skillFrames),
		AnimationLength: skillFrames[action.InvalidAction],
		CanQueueAfter:   skillFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) skillTicker(src int) {
	if c.skillSrc != src {
		return
	}

	if !c.StatusIsActive(skillTapKey) {
		return
	}

	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Skill (DoT)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupAnastasyaSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillCrown[c.TalentLvlSkill()],
	}

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.PrimaryTarget(), nil, 6)
	c.Core.QueueAttack(ai, ap, 0, 0)

	c.toStellar(&ai, skillCrownSSC[c.TalentLvlSkill()], skillCrownSSw[c.TalentLvlSkill()])
	c.Core.QueueAttack(ai, ap, 4, 4)

	c.burstLoveOnSkillTick(ap)
	c.QueueCharTask(func() {
		c.skillTicker(src)
	}, 118)
}

func (c *char) skillHold(_ map[string]int) (action.Info, error) {
	src := c.Core.F
	c.skillSrc = src

	c.QueueCharTask(func() {
		c.a1OnSkill()
		c.AddStatus(skillHoldKey, 15*60, true)
		c.SetCD(action.ActionSkill, 15*60)
		c.c2OnSkillHonor()
		c.c6OnSkillHonor()
	}, 15)

	c.QueueCharTask(func() {
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Skill (Hold)",
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       skillHold[c.TalentLvlSkill()],
		}

		ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 6)
		c.Core.QueueAttack(ai, ap, 0, 0, c.particleCB)
	}, skillHoldHitmark)

	return action.Info{
		Frames:          frames.NewAbilFunc(skillHoldFrames),
		AnimationLength: skillHoldFrames[action.InvalidAction],
		CanQueueAfter:   skillHoldFrames[action.ActionDash], // earliest cancel
		State:           action.SkillState,
	}, nil
}

func (c *char) particleCB(a info.AttackCB) {
	if a.Target.Type() != info.TargettableEnemy {
		return
	}
	if c.StatusIsActive(skillParticleICDKey) {
		return
	}
	c.AddStatus(skillParticleICDKey, 15*60, true)
	c.Core.QueueParticle(c.Base.Key.String(), 5, attributes.Cryo, c.ParticleDelay)
}

// plainUnsealTarget resolves a plain E (no unseal param) pressed in Honor while
// teammates are still sealed by "The Evernight Yields to Dawn". In game that
// press casts Doom on a sealed teammate rather than the normal skill (which is
// on cooldown), so rotations such as KQM's `hE (N3) Q N3D N3D N3E N3E N3E N3`
// can be written with a plain `skill`.
// Sources (beta talent text via wiki.bittopup.com/genshin/characters/10000149
// and the official rotation card "hold E, Q, N x5, E x3") say Doom's stages are
// performed in sequence by pressing Elemental Skill and only once a teammate's
// Seal has ended; none says which sealed teammate a plain E releases. We use
// the first sealed teammate in party order, and wait for unsealReady like an
// explicit `skill[unseal=N]` does.
// Returns the 1-indexed party slot to unseal, preferring a teammate that is
// already ready to be unsealed.
func (c *char) plainUnsealTarget() (int, bool) {
	if c.getBlessing() != honor {
		return 0, false
	}
	first := -1
	for _, char := range c.Core.Player.Chars() {
		if char.Index() == c.Index() || !char.Sealed {
			continue
		}
		if c.unsealReady[char.Index()] {
			return char.Index() + 1, true
		}
		if first < 0 {
			first = char.Index()
		}
	}
	if first < 0 {
		return 0, false
	}
	return first + 1, true
}

type blessingState int

const (
	love blessingState = iota
	honor
)

func (c *char) getBlessing() blessingState {
	if c.StatusIsActive(skillHoldKey) {
		return honor
	}

	return love
}
