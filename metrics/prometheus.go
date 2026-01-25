package metrics

import (
	"strconv"

	"github.com/asama-ai/numanode_exporter/model"
	"github.com/prometheus/client_golang/prometheus"
)

// FormatTopologyMetrics formats NUMA topology data into Prometheus metrics
func FormatTopologyMetrics(metric *prometheus.GaugeVec, nodes []*model.NUMANode) {
	for _, numaNode := range nodes {
		for _, cpu := range numaNode.CPUs {
			metric.WithLabelValues(
				strconv.Itoa(numaNode.ID),
				strconv.Itoa(cpu.ID),
				strconv.Itoa(cpu.CoreID),
				strconv.Itoa(cpu.SocketID),
				cpu.ThreadSiblings,
			).Set(1)
		}
	}
}
