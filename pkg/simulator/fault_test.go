package simulator

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/genshinsim/gcsim/pkg/gcs/ast"
	"github.com/genshinsim/gcsim/pkg/gcs/eval"
	"github.com/genshinsim/gcsim/pkg/simulation"
)

// Line 13 (1-based, counted from the first line of the whole config) holds
// the failing high_plunge, the second action on that line.
const faultConfig = `kazuha char lvl=90/90 cons=0 talent=9,9,9;
kazuha add weapon="favoniussword" refine=1 lvl=90/90;
bennett char lvl=90/90 cons=0 talent=9,9,9;
bennett add weapon="favoniussword" refine=1 lvl=90/90;
xingqiu char lvl=90/90 cons=0 talent=9,9,9;
xingqiu add weapon="favoniussword" refine=1 lvl=90/90;
xiangling char lvl=90/90 cons=0 talent=9,9,9;
xiangling add weapon="favoniuslance" refine=1 lvl=90/90;
options iteration=1 duration=30 swap_delay=12;
target lvl=100 resist=0.1 hp=100000000;
energy every interval=480,720 amount=1;
active kazuha;
kazuha attack:2, high_plunge[collision=1];
`

type testFault struct {
	Line   int            `json:"line"`
	Col    int            `json:"col"`
	Frame  int            `json:"frame"`
	Char   string         `json:"char"`
	Action string         `json:"action"`
	Params map[string]int `json:"params"`
	Recent []struct {
		Frame  int            `json:"frame"`
		Char   string         `json:"char"`
		Action string         `json:"action"`
		Params map[string]int `json:"params"`
		Line   int            `json:"line"`
		Col    int            `json:"col"`
	} `json:"recent"`
}

func TestActionFaultTrailer(t *testing.T) {
	file := ast.NewFile()
	simcfg, gcsl, err := Parse(file, faultConfig)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c, err := simulation.NewCore(1, false, simcfg)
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
	_, err = s.Run()
	if err == nil {
		t.Fatal("expected the high_plunge to fail")
	}

	msg := err.Error()
	head, trailer, ok := strings.Cut(msg, "\n＠＠fault ")
	if !ok {
		t.Fatalf("no fault trailer in %q", msg)
	}
	if want := "error encountered on kaedeharakazuha executing high_plunge: high_plunge can only be used while airborne"; head != want {
		t.Errorf("first line changed:\n got %q\nwant %q", head, want)
	}

	var f testFault
	if err := json.Unmarshal([]byte(trailer), &f); err != nil {
		t.Fatalf("trailer is not json: %v\n%s", err, trailer)
	}
	if f.Line != 13 || f.Col != 18 {
		t.Errorf("position: got %d:%d, want 13:18", f.Line, f.Col)
	}
	if f.Char != "kaedeharakazuha" || f.Action != "high_plunge" || f.Params["collision"] != 1 || len(f.Params) != 1 {
		t.Errorf("unexpected fault %+v", f)
	}
	if f.Frame <= 0 {
		t.Errorf("frame should be past 0, got %d", f.Frame)
	}
	if len(f.Recent) != 2 {
		t.Fatalf("want the 2 attacks in recent, got %+v", f.Recent)
	}
	for i, r := range f.Recent {
		if r.Char != "kaedeharakazuha" || r.Action != "attack" || r.Line != 13 || r.Col != 8 || r.Params == nil {
			t.Errorf("recent[%d] = %+v", i, r)
		}
		if r.Frame > f.Frame || (i > 0 && r.Frame <= f.Recent[i-1].Frame) {
			t.Errorf("recent[%d] frame %d out of order", i, r.Frame)
		}
	}
}
