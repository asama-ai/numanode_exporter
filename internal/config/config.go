package config

import (
	"github.com/alecthomas/kingpin/v2"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/common/promslog/flag"
	"github.com/prometheus/common/version"
	"github.com/prometheus/exporter-toolkit/web"
	"github.com/prometheus/exporter-toolkit/web/kingpinflag"
)

// Config holds the application configuration
type Config struct {
	MetricsPath            string
	DisableExporterMetrics bool
	ToolkitFlags           *web.FlagConfig
	LogConfig              *promslog.Config
}

// ParseFlags parses command line flags and returns the configuration
func ParseFlags() *Config {
	kingpin.Version(version.Print("numanode_exporter"))
	var (
		metricsPath = kingpin.Flag(
			"web.telemetry-path",
			"Path under which to expose metrics.",
		).Default("/metrics").String()
		disableExporterMetrics = kingpin.Flag(
			"web.disable-exporter-metrics",
			"Exclude metrics about the exporter itself (promhttp_*, process_*, go_*).",
		).Bool()
		toolkitFlags = kingpinflag.AddFlags(kingpin.CommandLine, ":9102")
	)

	promslogConfig := &promslog.Config{}
	flag.AddFlags(kingpin.CommandLine, promslogConfig)
	kingpin.HelpFlag.Short('h')
	kingpin.Parse()

	return &Config{
		MetricsPath:            *metricsPath,
		DisableExporterMetrics: *disableExporterMetrics,
		ToolkitFlags:           toolkitFlags,
		LogConfig:              promslogConfig,
	}
}
