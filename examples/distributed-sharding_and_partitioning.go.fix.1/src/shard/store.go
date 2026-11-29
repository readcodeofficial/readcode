package shard

import (
	"fmt"
	"sync"
)

// Node is one storage node; in production it is a remote process.
type Node struct {
	mu   sync.Mutex
	data map[string]string
}

func NewNode() *Node {
	return &Node{data: make(map[string]string)}
}

func (n *Node) Put(key, value string) {
	n.mu.Lock()
	n.data[key] = value
	n.mu.Unlock()
}

func (n *Node) Get(key string) (string, bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	v, ok := n.data[key]
	return v, ok
}

func (n *Node) Len() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.data)
}

// Store writes each device's latest reading to its primary node and its
// replica, and reads from the primary.
type Store struct {
	router *Router
	nodes  map[string]*Node
}

func NewStore(router *Router, nodes map[string]*Node) (*Store, error) {
	for _, name := range router.Nodes() {
		if nodes[name] == nil {
			return nil, fmt.Errorf("shard: no backend for node %q", name)
		}
	}
	return &Store{router: router, nodes: nodes}, nil
}

func (s *Store) Put(deviceID, reading string) {
	s.nodes[s.router.Primary(deviceID)].Put(deviceID, reading)
	s.nodes[s.router.Replica(deviceID)].Put(deviceID, reading)
}

func (s *Store) Get(deviceID string) (string, bool) {
	return s.nodes[s.router.Primary(deviceID)].Get(deviceID)
}
