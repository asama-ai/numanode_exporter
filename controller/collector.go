package controller

import (
	"log/slog"

	metrics "github.com/asama-ai/numanode_exporter/metrics"
	"github.com/asama-ai/numanode_exporter/model"
	"github.com/prometheus/client_golang/prometheus"
)

// NumanodeCollector implements prometheus.Collector interface
// It coordinates the Model (data) and View (formatting) layers
type NumanodeCollector struct {
	modelService *model.Service
	numaMetric   *prometheus.GaugeVec
	logger       *slog.Logger
}

// NewNumanodeCollector creates a new Prometheus collector
func NewNumanodeCollector(logger *slog.Logger) (*NumanodeCollector, error) {
	return &NumanodeCollector{
		modelService: model.NewService(logger),
		numaMetric:   metrics.NewNumaMetric(),
		logger:       logger,
	}, nil
}

// Describe implements prometheus.Collector interface
func (nc *NumanodeCollector) Describe(ch chan<- *prometheus.Desc) {
	nc.numaMetric.Describe(ch)
}

// Collect implements prometheus.Collector interface
func (nc *NumanodeCollector) Collect(ch chan<- prometheus.Metric) {
	// Reset metrics to prevent stale data from previous collections
	nc.numaMetric.Reset()

	numaData, err := nc.modelService.CollectNumaInfo()
	if err != nil {
		nc.logger.Error("failed to collect NUMA data", "err", err)
		nc.numaMetric.Collect(ch)
		return
	}

	if len(numaData) == 0 {
		nc.logger.Warn("no NUMA data collected")
		nc.numaMetric.Collect(ch)
		return
	}

	metrics.FormatNumaInfoMetrics(nc.numaMetric, numaData)

	nc.numaMetric.Collect(ch)
}
