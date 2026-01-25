/*
Copyright 2023.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"fmt"
	stdlog "log"
	"log/slog"
	"net/http"

	"github.com/asama-ai/numanode_exporter/controller"
	"github.com/prometheus/client_golang/prometheus"
	promcollectors "github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"
)

// slogWriter adapts slog.Logger to io.Writer for promhttp
type slogWriter struct {
	logger *slog.Logger
}

func (w *slogWriter) Write(p []byte) (n int, err error) {
	w.logger.Error(string(p))
	return len(p), nil
}

// handler wraps the HTTP handler for metrics
type handler struct {
	metricsHandler          http.Handler
	exporterMetricsRegistry *prometheus.Registry
	includeExporterMetrics  bool
	logger                  *slog.Logger
}

func newHandler(includeExporterMetrics bool, logger *slog.Logger) (*handler, error) {
	h := &handler{
		exporterMetricsRegistry: prometheus.NewRegistry(),
		includeExporterMetrics:  includeExporterMetrics,
		logger:                  logger,
	}
	if h.includeExporterMetrics {
		h.exporterMetricsRegistry.MustRegister(
			promcollectors.NewProcessCollector(promcollectors.ProcessCollectorOpts{}),
			promcollectors.NewGoCollector(),
		)
	}

	nc, err := controller.NewNumanodeCollector(logger)
	if err != nil {
		return nil, fmt.Errorf("couldn't create collector: %s", err)
	}

	r := prometheus.NewRegistry()

	// Create version collector
	versionCollector := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "numanode_exporter_build_info",
			Help: "A metric with a constant '1' value labeled by version, revision, branch, and goversion from which numanode_exporter was built.",
		},
		[]string{"version", "revision", "branch", "goversion"},
	)
	versionCollector.WithLabelValues(version.Version, version.Revision, version.Branch, version.GoVersion).Set(1)
	r.MustRegister(versionCollector)

	if err := r.Register(nc); err != nil {
		return nil, fmt.Errorf("couldn't register numanode collector: %s", err)
	}

	h.metricsHandler = promhttp.HandlerFor(
		prometheus.Gatherers{h.exporterMetricsRegistry, r},
		promhttp.HandlerOpts{
			ErrorLog:      stdlog.New(&slogWriter{logger: logger}, "", 0),
			ErrorHandling: promhttp.ContinueOnError,
			Registry:      h.exporterMetricsRegistry,
		},
	)

	if h.includeExporterMetrics {
		h.metricsHandler = promhttp.InstrumentMetricHandler(
			h.exporterMetricsRegistry, h.metricsHandler,
		)
	}

	return h, nil
}

// ServeHTTP implements http.Handler.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.metricsHandler.ServeHTTP(w, r)
}
