package shard

import "errors"

var ErrNoNodes = errors.New("shard: cluster has no nodes")

// Router decides which storage node owns a partition key. Nodes are given as
// name -> address so operators can rename or readdress them in the cluster
// config without touching code.
type Router struct {
	names []string
	addrs map[string]string
}

func NewRouter(nodes map[string]string) (*Router, error) {
	if len(nodes) == 0 {
		return nil, ErrNoNodes
	}
	r := &Router{addrs: make(map[string]string, len(nodes))}
	for name, addr := range nodes {
		r.names = append(r.names, name)
		r.addrs[name] = addr
	}
	return r, nil
}

// Primary returns the name of the node that owns key.
func (r *Router) Primary(key string) string {
	return r.names[int(hashKey(key))%len(r.names)]
}

// Replica returns the node that holds the second copy of key: the next node
// after the primary, wrapping around.
func (r *Router) Replica(key string) string {
	i := int(hashKey(key)) % len(r.names)
	return r.names[(i+1)%len(r.names)]
}

// Addr returns the network address of a node.
func (r *Router) Addr(name string) string {
	return r.addrs[name]
}

// Nodes lists the node names in slot order.
func (r *Router) Nodes() []string {
	return append([]string(nil), r.names...)
}
