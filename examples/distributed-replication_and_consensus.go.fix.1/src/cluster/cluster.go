package cluster

import (
	"errors"

	"exercise/src/raft"
	"exercise/src/replog"
	"exercise/src/transport"
)

var (
	ErrNotLeader    = errors.New("cluster: node is not the leader")
	ErrNotCommitted = errors.New("cluster: write not committed by a quorum")
)

type Cluster struct {
	Net   *transport.Network
	nodes map[int]*raft.Node
}

func New(size int) *Cluster {
	c := &Cluster{Net: transport.New(), nodes: map[int]*raft.Node{}}
	for id := 1; id <= size; id++ {
		var peers []int
		for p := 1; p <= size; p++ {
			if p != id {
				peers = append(peers, p)
			}
		}
		c.nodes[id] = raft.NewNode(id, peers, c.Net)
	}
	return c
}

func (c *Cluster) Settle() {
	for m, ok := c.Net.Next(); ok; m, ok = c.Net.Next() {
		c.nodes[m.To].Handle(m.From, m.Body)
	}
}

func (c *Cluster) Campaign(id int) {
	c.nodes[id].Campaign()
	c.Settle()
}

// Sync runs two heartbeat rounds: one to replicate entries, one to spread the commit index.
func (c *Cluster) Sync(id int) {
	for i := 0; i < 2; i++ {
		c.nodes[id].Heartbeat()
		c.Settle()
	}
}

func (c *Cluster) Put(id int, key, value string) error {
	return c.write(id, replog.Command{Op: "put", Key: key, Value: value})
}

func (c *Cluster) Delete(id int, key string) error {
	return c.write(id, replog.Command{Op: "delete", Key: key})
}

func (c *Cluster) write(id int, cmd replog.Command) error {
	n := c.nodes[id]
	idx, ok := n.Propose(cmd)
	if !ok {
		return ErrNotLeader
	}
	c.Settle()
	if n.Role() != raft.Leader || n.CommitIndex() < idx {
		return ErrNotCommitted
	}
	return nil
}

func (c *Cluster) Get(id int, key string) (string, bool) { return c.nodes[id].Store().Get(key) }

func (c *Cluster) Role(id int) raft.Role { return c.nodes[id].Role() }
func (c *Cluster) Term(id int) uint64    { return c.nodes[id].Term() }
