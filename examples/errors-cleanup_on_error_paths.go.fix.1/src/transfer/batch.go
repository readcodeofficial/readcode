package transfer

import "fmt"

// Result summarises a batch run.
type Result struct {
	Done   int
	Failed []error
}

// Apply runs the moves in order. A failing move is recorded and does not
// stop the rest of the batch.
func (m *Mover) Apply(moves []Move) Result {
	var res Result
	for i, mv := range moves {
		if err := m.Move(mv); err != nil {
			res.Failed = append(res.Failed, fmt.Errorf("move %d (%s %s->%s): %w", i, mv.SKU, mv.From, mv.To, err))
			continue
		}
		res.Done++
	}
	return res
}

// Summary is a one-line description for the nightly job log.
func (r Result) Summary() string {
	return fmt.Sprintf("%d moved, %d failed", r.Done, len(r.Failed))
}
