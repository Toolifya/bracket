package main

import (
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/metrics"
)

// appMetrics is shared by the middleware and the /metrics endpoint.
var appMetrics = metrics.New()

// Metrics renders Prometheus text metrics for the running process.
func Metrics(c *http.Context) error {
	return appMetrics.Handler()(c)
}
