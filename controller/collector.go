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
	modelService   *model.Service
	topologyMetric *prometheus.GaugeVec
	logger         *slog.Logger
}

// NewNumanodeCollector creates a new Prometheus collector
func NewNumanodeCollector(logger *slog.Logger) (*NumanodeCollector, error) {
	return &NumanodeCollector{
		modelService:   model.NewService(logger),
		topologyMetric: metrics.NewTopologyMetric(),
		logger:         logger,
	}, nil
}

// Describe implements prometheus.Collector interface
func (nc *NumanodeCollector) Describe(ch chan<- *prometheus.Desc) {
	nc.topologyMetric.Describe(ch)
}

// Collect implements prometheus.Collector interface
func (nc *NumanodeCollector) Collect(ch chan<- prometheus.Metric) {
	topologyData, err := nc.modelService.CollectTopology()
	if err != nil {
		nc.logger.Error("failed to collect topology data", "err", err)
		nc.topologyMetric.Collect(ch)
		return
	}

	if len(topologyData) == 0 {
		nc.logger.Warn("no topology data collected")
		nc.topologyMetric.Collect(ch)
		return
	}

	metrics.FormatTopologyMetrics(nc.topologyMetric, topologyData)

	nc.topologyMetric.Collect(ch)
}
