package httpmetrics

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

var DurationBuckets = []float64{0.05, 0.1, 0.5, 1}

type hist struct {
	count   int
	sum     float64
	buckets []int // cumulative: buckets[i] counts observations <= DurationBuckets[i]
}

// Registry stores labelled counters and histograms.
type Registry struct {
	mu       sync.Mutex
	counters map[string]map[string]int
	hists    map[string]map[string]*hist
}

func NewRegistry() *Registry {
	return &Registry{counters: map[string]map[string]int{}, hists: map[string]map[string]*hist{}}
}

func key(labels map[string]string) string {
	parts := make([]string, 0, len(labels))
	for k, v := range labels {
		parts = append(parts, fmt.Sprintf("%s=%q", k, v))
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func (r *Registry) Inc(name string, labels map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.counters[name] == nil {
		r.counters[name] = map[string]int{}
	}
	r.counters[name][key(labels)]++
}

func (r *Registry) Observe(name string, labels map[string]string, v float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.hists[name] == nil {
		r.hists[name] = map[string]*hist{}
	}
	k := key(labels)
	h := r.hists[name][k]
	if h == nil {
		h = &hist{buckets: make([]int, len(DurationBuckets))}
		r.hists[name][k] = h
	}
	h.count++
	h.sum += v
	for i, ub := range DurationBuckets {
		if v <= ub {
			h.buckets[i]++
		}
	}
}

func (r *Registry) Series(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.counters[name])
}

func (r *Registry) Total(name string, match map[string]string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for k, n := range r.counters[name] {
		ok := true
		for mk, mv := range match {
			if !strings.Contains(k, fmt.Sprintf("%s=%q", mk, mv)) {
				ok = false
			}
		}
		if ok {
			total += n
		}
	}
	return total
}

func (r *Registry) Observations(name string) (int, float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count, sum := 0, 0.0
	for _, h := range r.hists[name] {
		count += h.count
		sum += h.sum
	}
	return count, sum
}

func (r *Registry) Bucket(name, labelKey string, upper float64) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	h := r.hists[name][labelKey]
	for i, ub := range DurationBuckets {
		if h != nil && ub == upper {
			return h.buckets[i]
		}
	}
	return 0
}

func (r *Registry) Expose() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var lines []string
	for name, series := range r.counters {
		for k, n := range series {
			lines = append(lines, fmt.Sprintf("%s{%s} %d", name, k, n))
		}
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func Key(labels map[string]string) string { return key(labels) }
