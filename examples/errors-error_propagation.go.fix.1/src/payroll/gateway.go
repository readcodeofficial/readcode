package payroll

// FakeGateway is an in-memory bank: it records every payout it is asked to
// send and fails the ones whose id has a configured error.
type FakeGateway struct {
	failures map[string]error
	sent     []string
}

func NewFakeGateway(failures map[string]error) *FakeGateway {
	return &FakeGateway{failures: failures}
}

func (g *FakeGateway) Send(p Payout) error {
	g.sent = append(g.sent, p.ID)
	return g.failures[p.ID]
}

// Sent lists the ids of every payout the gateway has seen, in order.
func (g *FakeGateway) Sent() []string {
	return append([]string(nil), g.sent...)
}
