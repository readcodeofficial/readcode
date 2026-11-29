package raft

import (
	"exercise/src/replog"
	"exercise/src/transport"
)

type Role int

const (
	Follower Role = iota
	Candidate
	Leader
)

type Sender interface {
	Send(m transport.Message) bool
}

type VoteRequest struct {
	Term, LastIndex, LastTerm uint64
	Candidate                 int
}

type VoteReply struct {
	Term    uint64
	Granted bool
}

type AppendRequest struct {
	Term, PrevIndex, PrevTerm, Commit uint64
	Entries                            []replog.Entry
}

type AppendReply struct {
	Term, Match uint64
	Success     bool
}
