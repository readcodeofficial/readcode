package replog

type Command struct{ Op, Key, Value string }

type Entry struct {
	Index, Term uint64
	Cmd         Command
}

type Log struct{ entries []Entry }

func New() *Log { return &Log{} }

func (l *Log) LastIndex() uint64 { return uint64(len(l.entries)) }
func (l *Log) LastTerm() uint64  { return l.TermAt(l.LastIndex()) }
func (l *Log) At(i uint64) Entry { return l.entries[i-1] }

func (l *Log) TermAt(i uint64) uint64 {
	if i == 0 || i > l.LastIndex() {
		return 0
	}
	return l.entries[i-1].Term
}

func (l *Log) Append(term uint64, cmd Command) Entry {
	e := Entry{Index: l.LastIndex() + 1, Term: term, Cmd: cmd}
	l.entries = append(l.entries, e)
	return e
}

func (l *Log) From(i uint64) []Entry {
	if i > l.LastIndex() {
		return nil
	}
	return append([]Entry(nil), l.entries[i-1:]...)
}

func (l *Log) Matches(prevIndex, prevTerm uint64) bool {
	return prevIndex == 0 || (prevIndex <= l.LastIndex() && l.TermAt(prevIndex) == prevTerm)
}

// Merge installs leader entries; the first disagreeing entry truncates the log.
func (l *Log) Merge(entries []Entry) {
	for _, e := range entries {
		if e.Index <= l.LastIndex() {
			if l.TermAt(e.Index) == e.Term {
				continue
			}
			l.entries = l.entries[:e.Index-1]
		}
		l.entries = append(l.entries, e)
	}
}

// UpToDate reports whether a candidate log is at least as complete as this one.
func (l *Log) UpToDate(lastIndex, lastTerm uint64) bool {
	if lastTerm != l.LastTerm() {
		return lastTerm > l.LastTerm()
	}
	return lastIndex >= l.LastIndex()
}
