package collector

import (
	"log/slog"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

// Namespace defines the common namespace to be used by all metrics.
const namespace = "numa"

type NumanodeCollector struct {
	totalNodesMetric    prometheus.Gauge
	processorInfoMetric *prometheus.GaugeVec
	socketTotalMetric   prometheus.Gauge
	logger              *slog.Logger
}

func NewNumanodeCollector(logger *slog.Logger) (*NumanodeCollector, error) {
	return &NumanodeCollector{
		totalNodesMetric: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "total_nodes",
				Help:      "Total number of NUMA nodes in the system.",
			},
		),
		processorInfoMetric: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "processor_info",
				Help:      "Processor information showing node, CPU, and socket relationship. Value is always 1.",
			},
			[]string{"node", "cpu", "socket"},
		),
		socketTotalMetric: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "socket_total",
				Help:      "Total number of sockets (physical processors) in the system.",
			},
		),
		logger: logger,
	}, nil
}

func (nc *NumanodeCollector) Describe(ch chan<- *prometheus.Desc) {
	nc.totalNodesMetric.Describe(ch)
	nc.processorInfoMetric.Describe(ch)
	nc.socketTotalMetric.Describe(ch)
}

func (nc *NumanodeCollector) Collect(ch chan<- prometheus.Metric) {
	// Collect topology data using the business logic wrapper
	topologyData, err := CollectTopologyData(nc.logger)
	if err != nil {
		nc.logger.Error("failed to collect topology data", "err", err)
		return
	}

	// Set total nodes metric
	nc.totalNodesMetric.Set(float64(topologyData.TotalNodes))
	nc.totalNodesMetric.Collect(ch)

	// Set processor_info metrics: node, cpu, socket
	for _, proc := range topologyData.Processors {
		nc.processorInfoMetric.WithLabelValues(
			strconv.Itoa(proc.NodeID),
			strconv.Itoa(proc.CPUID),
			strconv.Itoa(proc.SocketID),
		).Set(1)
	}
	nc.processorInfoMetric.Collect(ch)

	// Set socket_total metric
	nc.socketTotalMetric.Set(float64(topologyData.TotalSockets))
	nc.socketTotalMetric.Collect(ch)
}
