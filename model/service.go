package model

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strconv"
	"strings"
)

// Service contains business logic for topology collection
type Service struct {
	reader *TopologyReader
	logger *slog.Logger
}

// NewService creates a new service instance
func NewService(logger *slog.Logger) *Service {
	return &Service{
		reader: NewTopologyReader(),
		logger: logger,
	}
}

// CollectTopology collects NUMA topology information for all nodes
func (s *Service) CollectTopology() ([]*NUMANode, error) {
	var numaNodes []*NUMANode

	// Read all numa nodes from /sys/devices/system/node/
	nodeDirs, err := s.reader.ReadNodeDirectories()
	if err != nil {
		return nil, fmt.Errorf("failed to read node directory: %w", err)
	}

	// Traverse each NUMA node
	for _, nodeDir := range nodeDirs {
		if !nodeDir.IsDir() {
			continue
		}

		nodeName := nodeDir.Name()
		if !strings.HasPrefix(nodeName, "node") {
			continue
		}

		// Extract NUMA node number
		nodeNumStr := strings.TrimPrefix(nodeName, "node")
		nodeID, err := strconv.Atoi(nodeNumStr)
		if err != nil {
			s.logger.Debug("failed to parse node number", "node", nodeName, "err", err)
			continue
		}

		nodePath := filepath.Join(s.reader.BasePath, nodeName)

		// Collect all CPUs for this node
		numaNode, err := s.collectNodeInfo(nodeID, nodePath)
		if err != nil {
			s.logger.Debug("failed to collect node info", "node", nodeID, "err", err)
			continue
		}

		if numaNode != nil {
			numaNodes = append(numaNodes, numaNode)
		}
	}

	if len(numaNodes) == 0 {
		return nil, fmt.Errorf("no numa nodes found")
	}

	return numaNodes, nil
}

// collectNodeInfo collects CPU information for a single NUMA node
func (s *Service) collectNodeInfo(nodeID int, nodePath string) (*NUMANode, error) {
	var cpus []CPUInfo
	threadMap := make(map[string][]int) // Map thread_siblings_list string to CPU IDs

	// Traverse all CPU directories in this node
	entries, err := s.reader.ReadNodeDirectoryEntries(nodePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read node directory: %w", err)
	}

	for _, entry := range entries {
		entryPath := filepath.Join(nodePath, entry.Name())
		info, err := s.reader.StatEntry(entryPath)
		if err != nil {
			s.logger.Debug("failed to stat entry", "entry", entry.Name(), "err", err)
			continue
		}
		if !info.IsDir() {
			continue
		}

		if !strings.HasPrefix(entry.Name(), "cpu") {
			continue
		}

		// Extract CPU number
		cpuNumStr := strings.TrimPrefix(entry.Name(), "cpu")
		cpuID, err := strconv.Atoi(cpuNumStr)
		if err != nil {
			continue
		}

		// Get CPU info (ID, CoreID, SocketID)
		cpuInfo, err := s.reader.ReadCPUInfo(nodeID, cpuID)
		if err != nil {
			s.logger.Debug("failed to get CPU info", "node", nodeID, "cpu", cpuID, "err", err)
			continue
		}

		// Read thread_siblings_list
		threadSiblingsStr, err := s.reader.ReadThreadSiblings(nodeID, cpuID)
		if err != nil {
			s.logger.Debug("failed to read thread_siblings_list", "node", nodeID, "cpu", cpuID, "err", err)
			continue
		}

		// Store thread siblings string
		cpuInfo.ThreadSiblings = threadSiblingsStr

		// Parse thread siblings for grouping (e.g., "10-11" -> [10, 11])
		threadSiblings, err := ParseRangeList(threadSiblingsStr)
		if err != nil {
			s.logger.Debug("failed to parse thread_siblings_list", "node", nodeID, "cpu", cpuID, "data", threadSiblingsStr, "err", err)
			continue
		}

		// Group CPUs by their thread_siblings_list (same list = same core)
		if _, exists := threadMap[threadSiblingsStr]; !exists {
			threadMap[threadSiblingsStr] = threadSiblings
		}

		cpus = append(cpus, *cpuInfo)
	}

	// Convert threadMap to [][]int format (list of thread groups)
	var threads [][]int
	for _, threadGroup := range threadMap {
		threads = append(threads, threadGroup)
	}

	return &NUMANode{
		ID:      nodeID,
		CPUs:    cpus,
		Threads: threads,
	}, nil
}
