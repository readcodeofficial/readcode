package transport

type Message struct {
	From, To int
	Body     any
}

type Network struct {
	queue  []Message
	groups map[int]int
}

func New() *Network { return &Network{groups: map[int]int{}} }

// Partition cuts the listed groups off from each other; unlisted nodes share one more group.
func (n *Network) Partition(groups ...[]int) {
	n.groups = map[int]int{}
	for i, g := range groups {
		for _, id := range g {
			n.groups[id] = i + 1
		}
	}
}

func (n *Network) Heal() { n.groups = map[int]int{} }

// Send queues a message unless sender and receiver are partitioned.
func (n *Network) Send(m Message) bool {
	if n.groups[m.From] != n.groups[m.To] {
		return false
	}
	n.queue = append(n.queue, m)
	return true
}

func (n *Network) Next() (Message, bool) {
	if len(n.queue) == 0 {
		return Message{}, false
	}
	m := n.queue[0]
	n.queue = n.queue[1:]
	return m, true
}
