// Package metrics collects HTTP request metrics and renders them in the
// Prometheus text exposition format. It has no third-party dependencies and
// uses the matched route pattern (not the raw path) to keep label cardinality
// bounded.
package metrics

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Toolifya/bracket/http"
)

// DefaultBuckets are the histogram upper bounds in seconds.
var DefaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type requestKey struct {
	method string
	route  string
	status string
}

type durationKey struct {
	method string
	route  string
}

type histogram struct {
	buckets []uint64
	sum     float64
	total   uint64
}

// Registry collects request counts, duration histograms and an in-flight
// gauge. It is safe for concurrent use.
type Registry struct {
	mu        sync.Mutex
	upper     []float64
	requests  map[requestKey]uint64
	durations map[durationKey]*histogram
	inFlight  atomic.Int64
}

// New creates an empty registry with DefaultBuckets.
func New() *Registry {
	return &Registry{
		upper:     append([]float64(nil), DefaultBuckets...),
		requests:  make(map[requestKey]uint64),
		durations: make(map[durationKey]*histogram),
	}
}

// Observe records one request. Empty method or route values fall back to
// "UNKNOWN" and "unmatched".
func (r *Registry) Observe(method, route string, status int, duration time.Duration) {
	if r == nil {
		return
	}
	if method == "" {
		method = "UNKNOWN"
	}
	if route == "" {
		route = "unmatched"
	}
	seconds := duration.Seconds()
	if seconds < 0 {
		seconds = 0
	}

	requests := requestKey{method: method, route: route, status: strconv.Itoa(status)}
	durations := durationKey{method: method, route: route}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.requests[requests]++
	entry := r.durations[durations]
	if entry == nil {
		entry = &histogram{buckets: make([]uint64, len(r.upper))}
		r.durations[durations] = entry
	}
	entry.total++
	entry.sum += seconds
	for index, upper := range r.upper {
		if seconds <= upper {
			entry.buckets[index]++
			break
		}
	}
}

// Reset clears every metric. It is mainly useful in tests.
func (r *Registry) Reset() {
	if r == nil {
		return
	}
	r.mu.Lock()
	r.requests = make(map[requestKey]uint64)
	r.durations = make(map[durationKey]*histogram)
	r.inFlight.Store(0)
	r.mu.Unlock()
}

// Middleware records method, matched route, status and duration for each
// request. Register it inside the kernel chain; it uses Context.Route so
// parameterised paths share one label. The metrics endpoint itself is not
// authenticated; mount it behind auth when it is reachable from an untrusted
// network.
func (r *Registry) Middleware() http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if r == nil {
				return http.Internal("metrics: nil registry")
			}
			if c == nil || c.Request == nil || c.Writer == nil {
				return http.Internal("metrics: request context is missing")
			}
			start := time.Now()
			r.inFlight.Add(1)
			err := next(c)
			r.inFlight.Add(-1)

			route := "unmatched"
			if matched := c.Route(); matched != nil {
				route = matched.Pattern
			}
			r.Observe(c.Request.Method, route, c.Writer.Status(), time.Since(start))
			return err
		}
	}
}

// Handler serves the current metrics as Prometheus text.
func (r *Registry) Handler() http.HandlerFunc {
	return func(c *http.Context) error {
		if r == nil {
			return http.Internal("metrics: nil registry")
		}
		if c == nil || c.Writer == nil {
			return http.Internal("metrics: request context is missing")
		}
		c.Writer.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		c.Writer.Header().Set("Cache-Control", "no-store")
		_, err := c.Writer.Write([]byte(r.render()))
		return err
	}
}

func (r *Registry) render() string {
	r.mu.Lock()
	requests := make(map[requestKey]uint64, len(r.requests))
	for key, value := range r.requests {
		requests[key] = value
	}
	durations := make(map[durationKey]histogram, len(r.durations))
	for key, value := range r.durations {
		durations[key] = histogram{
			buckets: append([]uint64(nil), value.buckets...),
			sum:     value.sum,
			total:   value.total,
		}
	}
	upper := append([]float64(nil), r.upper...)
	inFlight := r.inFlight.Load()
	r.mu.Unlock()

	var output strings.Builder
	output.WriteString("# HELP http_requests_total Total HTTP requests handled.\n")
	output.WriteString("# TYPE http_requests_total counter\n")
	requestKeys := make([]requestKey, 0, len(requests))
	for key := range requests {
		requestKeys = append(requestKeys, key)
	}
	sort.Slice(requestKeys, func(i, j int) bool {
		if requestKeys[i].method != requestKeys[j].method {
			return requestKeys[i].method < requestKeys[j].method
		}
		if requestKeys[i].route != requestKeys[j].route {
			return requestKeys[i].route < requestKeys[j].route
		}
		return requestKeys[i].status < requestKeys[j].status
	})
	for _, key := range requestKeys {
		fmt.Fprintf(&output, "http_requests_total{method=\"%s\",route=\"%s\",status=\"%s\"} %d\n",
			escapeLabel(key.method), escapeLabel(key.route), escapeLabel(key.status), requests[key])
	}

	output.WriteString("# HELP http_request_duration_seconds HTTP request duration in seconds.\n")
	output.WriteString("# TYPE http_request_duration_seconds histogram\n")
	durationKeys := make([]durationKey, 0, len(durations))
	for key := range durations {
		durationKeys = append(durationKeys, key)
	}
	sort.Slice(durationKeys, func(i, j int) bool {
		if durationKeys[i].method != durationKeys[j].method {
			return durationKeys[i].method < durationKeys[j].method
		}
		return durationKeys[i].route < durationKeys[j].route
	})
	for _, key := range durationKeys {
		entry := durations[key]
		labels := fmt.Sprintf("method=\"%s\",route=\"%s\"", escapeLabel(key.method), escapeLabel(key.route))
		var cumulative uint64
		for index, bound := range upper {
			cumulative += entry.buckets[index]
			fmt.Fprintf(&output, "http_request_duration_seconds_bucket{%s,le=\"%s\"} %d\n",
				labels, formatFloat(bound), cumulative)
		}
		fmt.Fprintf(&output, "http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n", labels, entry.total)
		fmt.Fprintf(&output, "http_request_duration_seconds_sum{%s} %s\n", labels, formatFloat(entry.sum))
		fmt.Fprintf(&output, "http_request_duration_seconds_count{%s} %d\n", labels, entry.total)
	}

	output.WriteString("# HELP http_active_requests In-flight HTTP requests.\n")
	output.WriteString("# TYPE http_active_requests gauge\n")
	fmt.Fprintf(&output, "http_active_requests %d\n", inFlight)
	return output.String()
}

func escapeLabel(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\"", "\\\"")
	return strings.ReplaceAll(value, "\n", "\\n")
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}
