// Package rotations aggregates, across iterations, the passes through the
// config's outermost loop: how damage, duration and bursts vary from one
// rotation to the next inside a fight.
package rotations

import (
	calc "github.com/aclements/go-moremath/stats"
	"github.com/genshinsim/gcsim/pkg/agg"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/model"
	"github.com/genshinsim/gcsim/pkg/stats"
)

func init() {
	agg.Register(agg.Config{
		Name: "rotations",
		New:  NewAgg,
	})
}

type passBuffer struct {
	complete  uint32
	truncated uint32
	damage    *calc.StreamStats
	duration  *calc.StreamStats
	dps       *calc.StreamStats
	start     *calc.StreamStats
	bursts    []*calc.StreamStats
}

type buffer struct {
	chars      int
	iterations uint32
	passes     []*passBuffer
	// DPS of every complete non-opener pass, across iterations
	pooled *calc.Sample
}

func NewAgg(cfg *info.ActionList) (agg.Aggregator, error) {
	return &buffer{
		chars:  len(cfg.Characters),
		pooled: &calc.Sample{},
	}, nil
}

func (b *buffer) pass(i int) *passBuffer {
	for len(b.passes) <= i {
		p := &passBuffer{
			damage:   &calc.StreamStats{},
			duration: &calc.StreamStats{},
			dps:      &calc.StreamStats{},
			start:    &calc.StreamStats{},
			bursts:   make([]*calc.StreamStats, b.chars),
		}
		for c := range p.bursts {
			p.bursts[c] = &calc.StreamStats{}
		}
		b.passes = append(b.passes, p)
	}
	return b.passes[i]
}

func (b *buffer) Add(result stats.Result) {
	if len(result.Rotations) == 0 {
		return
	}
	b.iterations++
	for i, r := range result.Rotations {
		p := b.pass(i)
		if r.Truncated {
			p.truncated++
			continue
		}
		frames := r.End - r.Start
		if frames <= 0 {
			// an opener with no action before the loop
			continue
		}
		p.complete++
		dur := float64(frames) / 60
		dps := r.Damage / dur
		p.damage.Add(r.Damage)
		p.duration.Add(dur)
		p.dps.Add(dps)
		p.start.Add(float64(r.Start) / 60)
		for c := range p.bursts {
			n := 0
			if c < len(r.Bursts) {
				n = r.Bursts[c]
			}
			p.bursts[c].Add(float64(n))
		}
		if i > 0 {
			b.pooled.Xs = append(b.pooled.Xs, dps)
		}
	}
}

func (b *buffer) Flush(result *model.SimulationStatistics) {
	if b.iterations == 0 {
		return
	}
	out := &model.RotationStats{
		Iterations: b.iterations,
		Passes:     make([]*model.RotationPassStats, len(b.passes)),
	}
	for i, p := range b.passes {
		ps := &model.RotationPassStats{
			Complete:  p.complete,
			Truncated: p.truncated,
		}
		if p.complete > 0 {
			ps.Damage = agg.ToDescriptiveStats(p.damage)
			ps.Duration = agg.ToDescriptiveStats(p.duration)
			ps.Dps = agg.ToDescriptiveStats(p.dps)
			ps.Start = agg.ToDescriptiveStats(p.start)
			ps.Bursts = make([]*model.DescriptiveStats, len(p.bursts))
			for c, s := range p.bursts {
				ps.Bursts[c] = agg.ToDescriptiveStats(s)
			}
		}
		out.Passes[i] = ps
	}
	if len(b.pooled.Xs) > 0 {
		out.Dps = agg.ToOverviewStats(b.pooled)
	}
	result.Rotations = out
}
