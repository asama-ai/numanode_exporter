package sysreader

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/prometheus/procfs/sysfs"
)

// Reader reads sysfs information (NUMA nodes, CPUs, topology).
type Reader struct {
	sysfs  sysfs.FS
	logger *slog.Logger
}

// NewReader creates a new sysfs reader.
func NewReader(logger *slog.Logger) (*Reader, error) {
	fs, err := sysfs.NewDefaultFS()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize sysfs: %w", err)
	}
	return &Reader{sysfs: fs, logger: logger}, nil
}

// ParseRangeList parses range list strings like "0-3,8-11" or "0,1,2,3".
// Invalid parts are skipped; returns a non-nil slice (possibly empty) and no error.
func ParseRangeList(rangeList string) ([]int, error) {
	values := []int{}
	parts := strings.Split(rangeList, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				continue
			}
			start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err1 != nil || err2 != nil {
				continue
			}
			for i := start; i <= end; i++ {
				values = append(values, i)
			}
		} else {
			value, err := strconv.Atoi(part)
			if err != nil {
				continue
			}
			values = append(values, value)
		}
	}
	return values, nil
}

// GetAllCPUs returns all CPUs from sysfs.
func (r *Reader) GetAllCPUs() ([]sysfs.CPU, error) {
	return r.sysfs.CPUs()
}

// GetCPUTopology returns topology information for a CPU.
func (r *Reader) GetCPUTopology(cpu sysfs.CPU) (*sysfs.CPUTopology, error) {
	return cpu.Topology()
}

// BuildCPUToNodeMap reads /sys/devices/system/node/nodeX/cpulist and returns CPU ID → NUMA node ID.
func (r *Reader) BuildCPUToNodeMap() (map[int]int, error) {
	cpuToNodeMap := make(map[int]int)
	entries, err := os.ReadDir("/sys/devices/system/node")
	if err != nil {
		return nil, fmt.Errorf("failed to read node directory: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		nodeName := entry.Name()
		if !strings.HasPrefix(nodeName, "node") {
			continue
		}
		nodeID, err := strconv.Atoi(strings.TrimPrefix(nodeName, "node"))
		if err != nil {
			r.logger.Debug("failed to parse node number", "node", nodeName, "err", err)
			continue
		}
		cpulistPath := filepath.Join("/sys/devices/system/node", nodeName, "cpulist")
		data, err := os.ReadFile(cpulistPath)
		if err != nil {
			r.logger.Debug("failed to read cpulist", "node", nodeID, "err", err)
			continue
		}
		cpuIDs, err := ParseRangeList(strings.TrimSpace(string(data)))
		if err != nil {
			r.logger.Debug("failed to parse cpulist", "node", nodeID, "err", err)
			continue
		}
		for _, cpuID := range cpuIDs {
			cpuToNodeMap[cpuID] = nodeID
		}
	}
	return cpuToNodeMap, nil
}

// GetAllCPUsAndCPUToNodeMap returns all CPUs and CPU → NUMA node mapping.
func (r *Reader) GetAllCPUsAndCPUToNodeMap() ([]sysfs.CPU, map[int]int, error) {
	cpus, err := r.GetAllCPUs()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get CPUs: %w", err)
	}
	cpuToNodeMap, err := r.BuildCPUToNodeMap()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to build CPU to NUMA node mapping: %w", err)
	}
	return cpus, cpuToNodeMap, nil
}
