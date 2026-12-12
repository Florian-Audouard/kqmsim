package simulator

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
	"github.com/genshinsim/gcsim/pkg/stats"
)

const rotationTeam = `xingqiu char lvl=90/90 cons=6 talent=9,9,9;
xingqiu add weapon="sacrificialsword" refine=5 lvl=90/90;
xingqiu add stats hp=4780 atk=311 atk%=0.466 hydro%=0.466 cr=0.311;
xingqiu add stats atk%=0.4 cr=0.3 cd=0.6 er=0.2;
bennett char lvl=90/90 cons=6 talent=9,9,9;
bennett add weapon="favoniussword" refine=5 lvl=90/90;
bennett add stats hp=4780 atk=311 er=0.518 pyro%=0.466 cr=0.311;
xiangling char lvl=90/90 cons=6 talent=9,9,9;
xiangling add weapon="thecatch" refine=5 lvl=90/90;
xiangling add stats hp=4780 atk=311 atk%=0.466 pyro%=0.466 cr=0.311;
xiangling add stats atk%=0.4 cr=0.3 cd=0.6 er=0.2;
kazuha char lvl=90/90 cons=0 talent=9,9,9;
kazuha add weapon="favoniussword" refine=5 lvl=90/90;
kazuha add stats hp=4780 atk=311 em=187 em=187 em=187;
target lvl=100 resist=0.1;
energy every interval=480,720 amount=1;
active xingqiu;
`

// opener, then a loop whose xiangling burst only fires when ready, with a
// nested for that must not count as extra passes.
const rotationLoopConfig = rotationTeam + `options iteration=3 duration=90 swap_delay=12;
xingqiu skill, burst;
while 1 {
  xingqiu skill;
  if .xingqiu.burst.ready { xingqiu burst; }
  xingqiu attack;
  bennett skill;
  if .bennett.burst.ready { bennett burst; }
  if .xiangling.burst.ready { xiangling burst; }
  xiangling skill;
  kazuha skill, high_plunge;
  if .kazuha.burst.ready { kazuha burst; }
  for let i = 0; i < 2; i = i + 1 { kazuha attack; }
}
`

const rotationNoLoopConfig = rotationTeam + `options iteration=3 duration=20 swap_delay=12;
xingqiu skill, burst, attack;
bennett skill, burst;
`

func runOne(t *testing.T, cfg string) stats.Result {
	t.Helper()
	file := ast.NewFile()
	simcfg, gcsl, err := Parse(file, cfg)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c, err := simulation.NewCore(42, false, simcfg)
	if err != nil {
		t.Fatal(err)
	}
	e, err := eval.NewEvaluator(file, gcsl, c)
	if err != nil {
		t.Fatal(err)
	}
	s, err := simulation.New(simcfg, e, c)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestRotationPasses(t *testing.T) {
	res := runOne(t, rotationLoopConfig)
	r := res.Rotations
	if len(r) < 4 {
		t.Fatalf("want an opener and several passes, got %d", len(r))
	}
	if r[0].Start != 0 && r[0].Start != 1 {
		t.Errorf("opener should start at the first queued frame, got %d", r[0].Start)
	}
	// opener: xingqiu skill+burst, no other burst
	if r[0].Bursts[0] != 1 || r[0].Bursts[1]+r[0].Bursts[2]+r[0].Bursts[3] != 0 {
		t.Errorf("opener bursts = %v", r[0].Bursts)
	}
	var sum float64
	xlBursts := 0
	for i, p := range r {
		sum += p.Damage
		if len(p.Bursts) != 4 {
			t.Fatalf("pass %d: bursts len %d", i, len(p.Bursts))
		}
		if i > 0 && p.Start != r[i-1].End {
			t.Errorf("pass %d starts at %d, previous ended at %d", i, p.Start, r[i-1].End)
		}
		if p.End <= p.Start {
			t.Errorf("pass %d empty: %d..%d", i, p.Start, p.End)
		}
		if p.Truncated != (i == len(r)-1) {
			t.Errorf("pass %d truncated=%v", i, p.Truncated)
		}
		xlBursts += p.Bursts[2]
	}
	if r[len(r)-1].End != res.Duration {
		t.Errorf("last pass ends at %d, fight at %d", r[len(r)-1].End, res.Duration)
	}
	if math.Abs(sum-res.TotalDamage) > 1e-6*res.TotalDamage {
		t.Errorf("pass damage %v != total %v", sum, res.TotalDamage)
	}
	if xlBursts == 0 {
		t.Errorf("xiangling never bursted")
	}
}

func TestRotationNoLoop(t *testing.T) {
	res := runOne(t, rotationNoLoopConfig)
	if res.Rotations != nil {
		t.Errorf("no loop should give no rotations, got %+v", res.Rotations)
	}
}

func TestRotationStatistics(t *testing.T) {
	file := ast.NewFile()
	simcfg, gcsl, err := Parse(file, rotationLoopConfig)
	if err != nil {
		t.Fatal(err)
	}
	out, err := RunWithConfig(context.Background(), file, rotationLoopConfig, simcfg, gcsl, Options{}, timeNow())
	if err != nil {
		t.Fatal(err)
	}
	rs := out.Statistics.Rotations
	if rs == nil {
		t.Fatal("statistics.rotations missing")
	}
	if rs.Iterations != 3 || len(rs.Passes) < 4 {
		t.Fatalf("iterations %d passes %d", rs.Iterations, len(rs.Passes))
	}
	p1 := rs.Passes[1]
	if p1.Complete != 3 || p1.Dps == nil || len(p1.Bursts) != 4 {
		t.Errorf("pass 1 = %+v", p1)
	}
	if rs.Dps == nil || rs.Dps.Q2 == nil || *rs.Dps.Min <= 0 {
		t.Errorf("pooled dps = %+v", rs.Dps)
	}

	file = ast.NewFile()
	simcfg, gcsl, err = Parse(file, rotationNoLoopConfig)
	if err != nil {
		t.Fatal(err)
	}
	out, err = RunWithConfig(context.Background(), file, rotationNoLoopConfig, simcfg, gcsl, Options{}, timeNow())
	if err != nil {
		t.Fatal(err)
	}
	if out.Statistics.Rotations != nil {
		t.Errorf("no loop should leave statistics.rotations absent")
	}
}

func timeNow() time.Time { return time.Now() }
