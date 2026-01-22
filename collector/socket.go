package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// SocketNodeInfo represents the relationship between a socket and its NUMA nodes with cores
type SocketNodeInfo struct {
	NodeID int
	Cores  []int
}

// GetSocketToNodes returns a map of socket (processor) ID to array of SocketNodeInfo
// Each SocketNodeInfo contains the NUMA node ID and the CPU cores associated with that socket
func GetSocketToNodes() (map[int][]SocketNodeInfo, error) {
	socketToNodes := make(map[int][]SocketNodeInfo)

	// Get all nodes and their processors
	nodeProcessors, err := GetNodesToProcessors()
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}

	// For each node, get the socket ID for each processor/core
	for nodeID, processors := range nodeProcessors {
		for _, processorID := range processors {
			socketID, err := GetSocketIDForProcessor(nodeID, processorID)
			if err != nil {
				continue
			}

			// Add this node/core combination to the socket
			if socketToNodes[socketID] == nil {
				socketToNodes[socketID] = []SocketNodeInfo{}
			}

			// Check if this node already exists for this socket
			nodeExists := false
			for i, nodeInfo := range socketToNodes[socketID] {
				if nodeInfo.NodeID == nodeID {
					// Add core to existing node
					socketToNodes[socketID][i].Cores = append(socketToNodes[socketID][i].Cores, processorID)
					nodeExists = true
					break
				}
			}

			if !nodeExists {
				// Create new node entry
				socketToNodes[socketID] = append(socketToNodes[socketID], SocketNodeInfo{
					NodeID: nodeID,
					Cores:  []int{processorID},
				})
			}
		}
	}

	return socketToNodes, nil
}

// GetSocketIDForProcessor reads the physical_package_id from the CPU topology
// Tries node-specific path first, then falls back to standard CPU topology path
func GetSocketIDForProcessor(nodeID, processorID int) (int, error) {
	nodeName := fmt.Sprintf("node%d", nodeID)
	nodePath := filepath.Join(sysfsNodeBasePath, nodeName)

	// Try path: /sys/devices/system/node/nodeX/cpuY/topology/physical_package_id
	topologyPath := filepath.Join(nodePath, fmt.Sprintf("cpu%d", processorID), "topology", "physical_package_id")

	data, err := os.ReadFile(topologyPath)
	if err != nil {
		// Fallback to standard CPU topology path: /sys/devices/system/cpu/cpuY/topology/physical_package_id
		topologyPath = filepath.Join("/sys/devices/system/cpu", fmt.Sprintf("cpu%d", processorID), "topology", "physical_package_id")
		data, err = os.ReadFile(topologyPath)
		if err != nil {
			return 0, fmt.Errorf("failed to read physical_package_id from both paths: %w", err)
		}
	}

	socketID, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("failed to parse physical_package_id: %w", err)
	}

	return socketID, nil
}
