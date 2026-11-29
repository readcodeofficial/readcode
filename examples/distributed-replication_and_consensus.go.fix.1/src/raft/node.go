package raft

import (
	"exercise/src/kv"
	"exercise/src/replog"
	"exercise/src/transport"
)

type Node struct {
	id       int
	peers    []int
	net      Sender
	role     Role
	term     uint64
	votedFor int
	votes    map[int]bool

	log         *replog.Log
	commitIndex uint64
	lastApplied uint64
	nextIndex   map[int]uint64
	matchIndex  map[int]uint64
	store       *kv.Store
}

func NewNode(id int, peers []int, net Sender) *Node {
	return &Node{id: id, peers: peers, net: net, log: replog.New(), store: kv.New()}
}

func (n *Node) Role() Role          { return n.role }
func (n *Node) Term() uint64        { return n.term }
func (n *Node) CommitIndex() uint64 { return n.commitIndex }
func (n *Node) Store() *kv.Store    { return n.store }

func (n *Node) send(to int, body any) {
	n.net.Send(transport.Message{From: n.id, To: to, Body: body})
}

func (n *Node) Campaign() {
	n.role, n.votedFor = Candidate, n.id
	n.term++
	n.votes = map[int]bool{n.id: true}
	req := VoteRequest{n.term, n.log.LastIndex(), n.log.LastTerm(), n.id}
	for _, p := range n.peers {
		n.send(p, req)
	}
	n.maybeWin()
}

func (n *Node) maybeWin() {
	if n.role != Candidate || len(n.votes) < n.quorum() {
		return
	}
	n.role = Leader
	n.nextIndex, n.matchIndex = map[int]uint64{}, map[int]uint64{}
	for _, p := range n.peers {
		n.nextIndex[p] = n.log.LastIndex() + 1
	}
	n.log.Append(n.term, replog.Command{Op: "noop"})
	n.Heartbeat()
}

func (n *Node) Propose(cmd replog.Command) (uint64, bool) {
	if n.role != Leader {
		return 0, false
	}
	e := n.log.Append(n.term, cmd)
	n.Heartbeat()
	return e.Index, true
}

func (n *Node) Heartbeat() {
	if n.role != Leader {
		return
	}
	for _, p := range n.peers {
		n.replicate(p)
	}
}

func (n *Node) replicate(p int) {
	prev := n.nextIndex[p] - 1
	n.send(p, AppendRequest{n.term, prev, n.log.TermAt(prev), n.commitIndex, n.log.From(prev + 1)})
}

func (n *Node) Handle(from int, body any) {
	switch m := body.(type) {
	case VoteRequest:
		n.observeTerm(m.Term)
		grant := m.Term == n.term && (n.votedFor == 0 || n.votedFor == m.Candidate) &&
			n.log.UpToDate(m.LastIndex, m.LastTerm)
		if grant {
			n.votedFor = m.Candidate
		}
		n.send(from, VoteReply{n.term, grant})
	case VoteReply:
		n.observeTerm(m.Term)
		if n.role == Candidate && m.Term == n.term && m.Granted {
			n.votes[from] = true
			n.maybeWin()
		}
	case AppendRequest:
		n.onAppend(from, m)
	case AppendReply:
		n.onAppendReply(from, m)
	}
}

func (n *Node) observeTerm(t uint64) {
	if t > n.term {
		n.term, n.role, n.votedFor = t, Follower, 0
	}
}

func (n *Node) onAppend(from int, m AppendRequest) {
	n.observeTerm(m.Term)
	if m.Term < n.term || !n.log.Matches(m.PrevIndex, m.PrevTerm) {
		n.send(from, AppendReply{Term: n.term})
		return
	}
	n.role = Follower
	n.log.Merge(m.Entries)
	match := m.PrevIndex + uint64(len(m.Entries))
	if c := min(m.Commit, match); c > n.commitIndex {
		n.commitIndex = c
		n.applyCommitted()
	}
	n.send(from, AppendReply{n.term, match, true})
}

func (n *Node) onAppendReply(from int, m AppendReply) {
	n.observeTerm(m.Term)
	if n.role != Leader || m.Term != n.term {
		return
	}
	if !m.Success {
		n.nextIndex[from] = max(n.nextIndex[from]-1, 1)
		n.replicate(from)
		return
	}
	n.matchIndex[from] = max(n.matchIndex[from], m.Match)
	n.nextIndex[from] = n.matchIndex[from] + 1
	if n.advanceCommit() {
		n.Heartbeat()
	}
}
