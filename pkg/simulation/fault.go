package simulation

import (
	"encoding/json"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
)

// faultMarker starts the machine-readable trailer appended to the error of a
// failed action. Consumers split the error on "\n" + faultMarker + " ".
const faultMarker = "＠＠fault"

// recentActionsLen is how many successfully executed actions a fault reports.
const recentActionsLen = 8

type faultAction struct {
	Frame  int            `json:"frame"`
	Char   string         `json:"char"`
	Action string         `json:"action"`
	Params map[string]int `json:"params"`
	Line   int            `json:"line"`
	Col    int            `json:"col"`
}

type faultReport struct {
	Line   int            `json:"line"`
	Col    int            `json:"col"`
	Frame  int            `json:"frame"`
	Char   string         `json:"char"`
	Action string         `json:"action"`
	Params map[string]int `json:"params"`
	Recent []faultAction  `json:"recent"`
}

// recentActions is a fixed-size ring of the last executed actions.
type recentActions struct {
	buf  [recentActionsLen]faultAction
	next int
	n    int
}

func copyParams(p map[string]int) map[string]int {
	out := make(map[string]int, len(p))
	for k, v := range p {
		out[k] = v
	}
	return out
}

func (r *recentActions) push(frame int, q *action.Eval) {
	r.buf[r.next] = faultAction{
		Frame:  frame,
		Char:   q.Char.String(),
		Action: q.Action.String(),
		Params: q.Param, // abilities never mutate params; copied on report
		Line:   q.Line,
		Col:    q.Col,
	}
	r.next = (r.next + 1) % recentActionsLen
	if r.n < recentActionsLen {
		r.n++
	}
}

// list returns the recorded actions, oldest first.
func (r *recentActions) list() []faultAction {
	out := make([]faultAction, 0, r.n)
	start := (r.next - r.n + recentActionsLen) % recentActionsLen
	for i := range r.n {
		a := r.buf[(start+i)%recentActionsLen]
		a.Params = copyParams(a.Params)
		out = append(out, a)
	}
	return out
}

// actionError wraps a failed action's error. Its message keeps upstream's
// first line unchanged and appends the fault trailer.
type actionError struct {
	err     error
	trailer string
}

func (e *actionError) Error() string { return e.err.Error() + e.trailer }
func (e *actionError) Unwrap() error { return e.err }

func (s *Simulation) actionFault(q *action.Eval, err error) error {
	wrapped := fmt.Errorf("error encountered on %v executing %v: %w", q.Char.String(), q.Action.String(), err)
	report := faultReport{
		Line:   q.Line,
		Col:    q.Col,
		Frame:  s.C.F,
		Char:   q.Char.String(),
		Action: q.Action.String(),
		Params: copyParams(q.Param),
		Recent: s.recent.list(),
	}
	b, jerr := json.Marshal(report)
	if jerr != nil {
		return wrapped
	}
	return &actionError{err: wrapped, trailer: "\n" + faultMarker + " " + string(b)}
}
