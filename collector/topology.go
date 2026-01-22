package collector

import (
	"fmt"
	"log/slog"
)

// ProcessorInfo represents processor information with node, CPU, and socket
type ProcessorInfo struct {
	NodeID   int
	CPUID    int
	SocketID int
}

// TopologyData contains all collected NUMA topology information
type TopologyData struct {
	TotalNodes   int
	TotalSockets int
	Processors   []ProcessorInfo
}

// CollectTopologyData collects all NUMA topology information
// This is the business logic wrapper that fetches the actual data
func CollectTopologyData(logger *slog.Logger) (*TopologyData, error) {
	// Get all nodes and their processors
	nodeProcessors, err := GetNodesToProcessors()
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}

	if len(nodeProcessors) == 0 {
		return nil, fmt.Errorf("no numa nodes found")
	}

	totalNodes := len(nodeProcessors)
	socketSet := make(map[int]bool)
	var processors []ProcessorInfo

	// Collect processor info: node, cpu, socket
	for nodeID, cpuList := range nodeProcessors {
		for _, cpuID := range cpuList {
			// Get socket (processor) ID for this CPU core
			socketID, err := GetSocketIDForProcessor(nodeID, cpuID)
			if err != nil {
				logger.Debug("failed to get socket ID", "node", nodeID, "cpu", cpuID, "err", err)
				continue
			}

			// Track unique sockets
			socketSet[socketID] = true

			// Store processor info
			processors = append(processors, ProcessorInfo{
				NodeID:   nodeID,
				CPUID:    cpuID,
				SocketID: socketID,
			})
		}
	}

	return &TopologyData{
		TotalNodes:   totalNodes,
		TotalSockets: len(socketSet),
		Processors:   processors,
	}, nil
}
