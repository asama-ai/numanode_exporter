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
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/user"

	"github.com/alecthomas/kingpin/v2"
	"github.com/asama-ai/numanode_exporter/internal/config"
	"github.com/asama-ai/numanode_exporter/internal/metrics"
	"github.com/asama-ai/numanode_exporter/internal/sysreader"
	"github.com/asama-ai/numanode_exporter/internal/topology"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/common/version"
	"github.com/prometheus/exporter-toolkit/web"
)

func main() {
	cfg := config.ParseFlags()
	logger := promslog.New(cfg.LogConfig)

	kingpin.Version(version.Print("numanode_exporter"))
	kingpin.CommandLine.UsageWriter(os.Stdout)

	logger.Info("starting numanode_exporter", "version", version.Info())
	logger.Info("build context", "context", version.BuildContext())
	if user, err := user.Current(); err == nil && user.Uid == "0" {
		logger.Warn("Numanode Exporter is running as root user. This exporter is designed to run as unprivileged user, root is not required.")
	}

	// Initialize sysfs reader
	reader, err := sysreader.NewReader(logger)
	if err != nil {
		logger.Error("Failed to create sysfs reader", "err", err)
		os.Exit(1)
	}

	topologyBuilder, err := topology.NewBuilder(reader, logger)
	if err != nil {
		logger.Error("Failed to create topology builder", "err", err)
		os.Exit(1)
	}

	collector, err := metrics.NewCollector(topologyBuilder, logger)
	if err != nil {
		logger.Error("Failed to create metrics collector", "err", err)
		os.Exit(1)
	}

	// Create metrics handler (resource-agnostic; uses composed collector)
	metricsHandler, err := metrics.NewHandler(!cfg.DisableExporterMetrics, logger, collector)
	if err != nil {
		logger.Error("Failed to create metrics handler", "err", err)
		os.Exit(1)
	}

	http.Handle(cfg.MetricsPath, metricsHandler)
	if cfg.MetricsPath != "/" {
		landingConfig := web.LandingConfig{
			Name:        "Numanode Exporter",
			Description: "Prometheus Numanode Topology Exporter",
			Version:     version.Info(),
			Links: []web.LandingLinks{
				{
					Address: cfg.MetricsPath,
					Text:    "Metrics",
				},
			},
		}
		landingPage, err := web.NewLandingPage(landingConfig)
		if err != nil {
			logger.Error("Error creating landing page", "err", err)
			os.Exit(1)
		}
		http.Handle("/", landingPage)
	}

	server := &http.Server{}
	if err := web.ListenAndServe(server, cfg.ToolkitFlags, logger); err != nil {
		logger.Error("Server error", "err", err)
		os.Exit(1)
	}
}
