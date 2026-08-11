// Package lib is the host-agent absorb surface for numanode_exporter.
package lib

import (
	"fmt"
	"log/slog"

	"github.com/asama-ai/numanode_exporter/internal/metrics"
	"github.com/asama-ai/numanode_exporter/internal/sysreader"
	"github.com/asama-ai/numanode_exporter/internal/topology"
	"github.com/prometheus/client_golang/prometheus"
)

// NewCollector builds the NUMA topology prometheus.Collector.
func NewCollector(logger *slog.Logger) (prometheus.Collector, error) {
	if logger == nil {
		logger = slog.Default()
	}
	reader, err := sysreader.NewReader(logger)
	if err != nil {
		return nil, fmt.Errorf("sysreader: %w", err)
	}
	builder, err := topology.NewBuilder(reader, logger)
	if err != nil {
		return nil, fmt.Errorf("topology: %w", err)
	}
	return metrics.NewCollector(builder, logger)
}
