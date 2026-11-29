package raft

// quorum is the number of nodes, the local one included, that must agree
// before a decision (an election or a commit) is final.
func (n *Node) quorum() int {
	return len(n.peers)/2 + 1
}

func (n *Node) advanceCommit() bool {
	moved := false
	for idx := n.log.LastIndex(); idx > n.commitIndex; idx-- {
		if n.log.TermAt(idx) != n.term {
			break
		}
		count := 1
		for _, p := range n.peers {
			if n.matchIndex[p] >= idx {
				count++
			}
		}
		if count >= n.quorum() {
			n.commitIndex = idx
			moved = true
			break
		}
	}
	n.applyCommitted()
	return moved
}

func (n *Node) applyCommitted() {
	for n.lastApplied < n.commitIndex {
		n.lastApplied++
		e := n.log.At(n.lastApplied)
		if err := n.store.Apply(e.Index, e.Cmd); err != nil {
			panic(err)
		}
	}
}
