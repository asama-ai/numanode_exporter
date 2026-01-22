package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	sysfsNodeBasePath = "/sys/devices/system/node"
)

// GetNodesToProcessors returns a map of node number to array of processor IDs
func GetNodesToProcessors() (map[int][]int, error) {
	nodeProcessors := make(map[int][]int)

	// Read all numa nodes from /sys/devices/system/node/
	nodeDirs, err := os.ReadDir(sysfsNodeBasePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read node directory: %w", err)
	}

	// Iterate through each node directory (e.g., node0, node1, ...)
	for _, nodeDir := range nodeDirs {
		if !nodeDir.IsDir() {
			continue
		}

		nodeName := nodeDir.Name()
		if !strings.HasPrefix(nodeName, "node") {
			continue
		}

		// Extract numa node number
		nodeNumStr := strings.TrimPrefix(nodeName, "node")
		nodeNum, err := strconv.Atoi(nodeNumStr)
		if err != nil {
			continue
		}

		nodePath := filepath.Join(sysfsNodeBasePath, nodeName)

		// Get all CPU cores (processors) for this numa node
		processors, err := GetProcessorsForNode(nodePath)
		if err != nil {
			continue
		}

		nodeProcessors[nodeNum] = processors
	}

	return nodeProcessors, nil
}
