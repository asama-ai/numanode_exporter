package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

const namespace = "numa_node"

// NewNumaMetric creates a new Prometheus metric for NUMA information
func NewNumaMetric() *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "processor_info",
			Help:      "NUMA topology information showing node, CPU, core, socket, and thread siblings. Value is always 1.",
		},
		[]string{"node", "cpu", "core_id", "socket_id", "thread_siblings"},
	)
}
