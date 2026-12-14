package simulator

import (
	"context"
	"fmt"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"google.golang.org/protobuf/proto"
)

const seedRotation = `while 1 {
  xingqiu skill, burst, attack;
  bennett skill, burst;
  xiangling skill, burst;
  kazuha skill, high_plunge, burst;
}
`

func runSeeded(t *testing.T, options string, opts Options) *seededRun {
	t.Helper()
	cfg := rotationTeam + options + seedRotation
	file := ast.NewFile()
	simcfg, gcsl, err := Parse(file, cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := RunWithConfig(context.Background(), file, cfg, simcfg, gcsl, opts, timeNow())
	if err != nil {
		t.Fatal(err)
	}
	return &seededRun{stats: out.Statistics, sampleSeed: out.SampleSeed}
}

type seededRun struct {
	stats      proto.Message
	sampleSeed string
}

func (a *seededRun) equal(b *seededRun) bool {
	return proto.Equal(a.stats, b.stats) && a.sampleSeed == b.sampleSeed
}

// A fixed seed replays the same fights: same seed gives bit-identical
// statistics whatever the worker count, a different seed does not.
func TestFixedSeedIsReproducible(t *testing.T) {
	const iters = 40
	opt := func(workers int, seed string) string {
		return fmt.Sprintf("options iteration=%d duration=30 swap_delay=12 workers=%d%s;\n", iters, workers, seed)
	}
	base := runSeeded(t, opt(1, " seed=12345"), Options{})
	for _, w := range []int{1, 3, 8, 20} {
		if got := runSeeded(t, opt(w, " seed=12345"), Options{}); !got.equal(base) {
			t.Errorf("workers=%d: statistics differ from workers=1 with the same seed", w)
		}
	}
	if got := runSeeded(t, opt(4, " seed=999"), Options{}); got.equal(base) {
		t.Errorf("a different seed gave identical statistics")
	}
	s := int64(12345)
	if got := runSeeded(t, opt(6, ""), Options{Seed: &s}); !got.equal(base) {
		t.Errorf("Options.Seed should match the config seed option")
	}
	if got := runSeeded(t, opt(6, " seed=999"), Options{Seed: &s}); !got.equal(base) {
		t.Errorf("Options.Seed should override the config seed option")
	}
}

func TestIterationSeed(t *testing.T) {
	seen := map[int64]bool{}
	for i := range 1000 {
		s := IterationSeed(7, i)
		if seen[s] {
			t.Fatalf("iteration %d repeats a seed", i)
		}
		seen[s] = true
		if s != IterationSeed(7, i) {
			t.Fatalf("iteration %d: seed not deterministic", i)
		}
	}
}
