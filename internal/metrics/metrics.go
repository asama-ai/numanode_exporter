package metrics

import (
	"fmt"
	stdlog "log"
	"log/slog"
	"net/http"

	"github.com/asama-ai/numanode_exporter/internal/topology"
	"github.com/prometheus/client_golang/prometheus"
	promcollectors "github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"
)

const namespace = "numa"

// NewTopologyMetric creates the Prometheus gauge for NUMA topology (node, CPU, core, socket, thread siblings).
func NewTopologyMetric() *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "topology_info",
			Help:      "NUMA topology information showing node, CPU, core, socket, and thread siblings. Value is always 1.",
		},
		[]string{"node", "cpu", "core_id", "socket_id", "thread_siblings"},
	)
}

// slogWriter adapts slog.Logger to io.Writer for promhttp
type slogWriter struct {
	logger *slog.Logger
}

func (w *slogWriter) Write(p []byte) (n int, err error) {
	w.logger.Error(string(p))
	return len(p), nil
}

// Collector implements prometheus.Collector by delegating to sub-collectors
type Collector struct {
	collectors []prometheus.Collector
}

// NewCollector creates a Prometheus collector with all topology sources.
func NewCollector(builder topology.ProcessorTopologyBuilder, logger *slog.Logger) (*Collector, error) {
	if builder == nil {
		return nil, fmt.Errorf("builder cannot be nil")
	}
	if logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}
	processorCollector := NewProcessorTopologyCollector(builder, NewTopologyMetric(), logger)
	return &Collector{
		collectors: []prometheus.Collector{processorCollector},
	}, nil
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	for _, col := range c.collectors {
		col.Describe(ch)
	}
}

// Collect implements prometheus.Collector.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	for _, col := range c.collectors {
		col.Collect(ch)
	}
}

// processorTopologyCollector collects processor (CPU) NUMA topology metrics.
type ProcessorTopologyCollector struct {
	builder        topology.ProcessorTopologyBuilder
	topologyMetric *prometheus.GaugeVec
	logger         *slog.Logger
}

func NewProcessorTopologyCollector(builder topology.ProcessorTopologyBuilder, metric *prometheus.GaugeVec, logger *slog.Logger) *ProcessorTopologyCollector {
	return &ProcessorTopologyCollector{builder: builder, topologyMetric: metric, logger: logger}
}

func (c *ProcessorTopologyCollector) Describe(ch chan<- *prometheus.Desc) {
	c.topologyMetric.Describe(ch)
}

func (c *ProcessorTopologyCollector) Collect(ch chan<- prometheus.Metric) {
	c.topologyMetric.Reset()
	topologyData, err := c.builder.BuildNUMATopology()
	if err != nil {
		c.logger.Error("failed to collect topology data", "err", err)
		c.topologyMetric.Collect(ch)
		return
	}
	if len(topologyData) == 0 {
		c.logger.Warn("no topology data collected")
		c.topologyMetric.Collect(ch)
		return
	}
	FormatTopologyMetrics(c.topologyMetric, topologyData)
	c.topologyMetric.Collect(ch)
}

// FormatTopologyMetrics writes NUMA topology into the given gauge.
func FormatTopologyMetrics(metric *prometheus.GaugeVec, nodes []*topology.NUMANode) {
	for _, numaNode := range nodes {
		for _, cpu := range numaNode.CPUs {
			metric.WithLabelValues(
				fmt.Sprintf("%d", numaNode.ID),
				fmt.Sprintf("%d", cpu.ID),
				fmt.Sprintf("%d", cpu.CoreID),
				fmt.Sprintf("%d", cpu.SocketID),
				cpu.ThreadSiblings,
			).Set(1)
		}
	}
}

// NewHandler returns an HTTP handler for metrics. Pass the composed Collector.
func NewHandler(includeExporterMetrics bool, logger *slog.Logger, collector *Collector) (http.Handler, error) {
	if collector == nil {
		return nil, fmt.Errorf("collector cannot be nil")
	}
	if logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	exporterMetricsRegistry := prometheus.NewRegistry()
	if includeExporterMetrics {
		exporterMetricsRegistry.MustRegister(
			promcollectors.NewProcessCollector(promcollectors.ProcessCollectorOpts{}),
			promcollectors.NewGoCollector(),
		)
	}

	r := prometheus.NewRegistry()
	versionCollector := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "numanode_exporter_build_info",
			Help: "A metric with a constant '1' value labeled by version, revision, branch, and goversion from which numanode_exporter was built.",
		},
		[]string{"version", "revision", "branch", "goversion"},
	)
	versionCollector.WithLabelValues(version.Version, version.Revision, version.Branch, version.GoVersion).Set(1)
	r.MustRegister(versionCollector)

	if err := r.Register(collector); err != nil {
		return nil, fmt.Errorf("couldn't register numanode collector: %w", err)
	}

	handler := promhttp.HandlerFor(
		prometheus.Gatherers{exporterMetricsRegistry, r},
		promhttp.HandlerOpts{
			ErrorLog:      stdlog.New(&slogWriter{logger: logger}, "", 0),
			ErrorHandling: promhttp.ContinueOnError,
			Registry:      exporterMetricsRegistry,
		},
	)

	if includeExporterMetrics {
		handler = promhttp.InstrumentMetricHandler(exporterMetricsRegistry, handler)
	}

	return handler, nil
}
