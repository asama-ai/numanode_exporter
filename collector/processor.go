package collector

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// GetProcessorsForNode reads CPU cores (processors) from the node directory
// CPUs are typically listed in /sys/devices/system/node/nodeX/cpulist or
// we can scan for cpu directories
func GetProcessorsForNode(nodePath string) ([]int, error) {
	var processors []int

	// Method 1: Try reading cpulist file if it exists
	cpulistPath := filepath.Join(nodePath, "cpulist")
	if data, err := os.ReadFile(cpulistPath); err == nil {
		// Parse cpulist format (e.g., "0-3,8-11" or "0,1,2,3")
		cpus, err := ParseRangeList(strings.TrimSpace(string(data)))
		if err == nil && len(cpus) > 0 {
			return cpus, nil
		}
	}

	// Method 2: Scan for cpu directories (cpu0, cpu1, etc.)
	entries, err := os.ReadDir(nodePath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		if strings.HasPrefix(entry.Name(), "cpu") {
			cpuNumStr := strings.TrimPrefix(entry.Name(), "cpu")
			cpuNum, err := strconv.Atoi(cpuNumStr)
			if err != nil {
				continue
			}
			processors = append(processors, cpuNum)
		}
	}

	return processors, nil
}
