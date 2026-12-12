package simulation

import "github.com/genshinsim/gcsim/pkg/stats"

// rotationTracker splits the fight into passes of the config's outermost
// loop. The evaluator tags every action with the pass it was queued in; a
// pass starts on the frame its first action is handed to the simulation.
type rotationTracker struct {
	chars  int
	passes []stats.RotationPass
	// cumulative damage when the current pass started
	startDamage float64
	looped      bool
}

func newRotationTracker(chars int) rotationTracker {
	return rotationTracker{
		chars:  chars,
		passes: []stats.RotationPass{{Bursts: make([]int, chars)}},
	}
}

// observe records that an action of the given pass was queued at frame f.
func (r *rotationTracker) observe(pass, f int, totalDamage float64) {
	if pass <= len(r.passes)-1 {
		return
	}
	// a pass body that queued no action is skipped: passes are numbered by
	// the order they were seen, not by the evaluator's count.
	r.looped = true
	r.close(f, totalDamage)
	r.passes = append(r.passes, stats.RotationPass{Start: f, Bursts: make([]int, r.chars)})
}

func (r *rotationTracker) burst(char int) {
	if char < 0 || char >= r.chars {
		return
	}
	r.passes[len(r.passes)-1].Bursts[char]++
}

func (r *rotationTracker) close(f int, totalDamage float64) {
	cur := &r.passes[len(r.passes)-1]
	cur.End = f
	cur.Damage = totalDamage - r.startDamage
	r.startDamage = totalDamage
}

// result finalises the passes at fight end; nil when the config never looped.
func (r *rotationTracker) result(f int, totalDamage float64) []stats.RotationPass {
	if !r.looped {
		return nil
	}
	r.close(f, totalDamage)
	r.passes[len(r.passes)-1].Truncated = true
	return r.passes
}
