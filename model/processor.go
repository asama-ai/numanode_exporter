package model

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// CPUInfo represents a single CPU core with its topology information
type CPUInfo struct {
	ID             int    // Logical CPU ID
	CoreID         int    // Physical core ID
	SocketID       int    // Socket (physical package) ID
	ThreadSiblings string // Thread siblings list (e.g., "10-11" or "0,1")
}

// ReadCPUInfo reads CPU topology information from /sys/devices/system/node
func (r *NumaReader) ReadCPUInfo(nodeID, cpuID int) (*CPUInfo, error) {
	cpuPath := filepath.Join(r.BasePath, fmt.Sprintf("node%d/cpu%d", nodeID, cpuID))

	// Read core_id
	corePath := filepath.Join(cpuPath, topologyDir, coreIDFile)
	coreIDData, err := os.ReadFile(corePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read core id: %w", err)
	}
	coreIDInt, err := strconv.Atoi(strings.TrimSpace(string(coreIDData)))
	if err != nil {
		return nil, fmt.Errorf("failed to convert core id to int: %w", err)
	}

	// Read socket_id (physical_package_id)
	socketPath := filepath.Join(cpuPath, topologyDir, socketIDFile)
	socketIDData, err := os.ReadFile(socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read socket id: %w", err)
	}
	socketIDInt, err := strconv.Atoi(strings.TrimSpace(string(socketIDData)))
	if err != nil {
		return nil, fmt.Errorf("failed to convert socket id to int: %w", err)
	}

	return &CPUInfo{
		ID:       cpuID,
		CoreID:   coreIDInt,
		SocketID: socketIDInt,
	}, nil
}

// ReadThreadSiblings reads thread_siblings_list from /sys/devices/system/node
func (r *NumaReader) ReadThreadSiblings(nodeID, cpuID int) (string, error) {
	cpuPath := filepath.Join(r.BasePath, fmt.Sprintf("node%d/cpu%d", nodeID, cpuID))
	threadSiblingsPath := filepath.Join(cpuPath, topologyDir, threadSiblingsFile)

	data, err := os.ReadFile(threadSiblingsPath)
	if err != nil {
		return "", fmt.Errorf("failed to read thread_siblings_list: %w", err)
	}

	return strings.TrimSpace(string(data)), nil
}

// collectNodeInfo collects processor/CPU information for a single NUMA node
func (s *Service) collectProcessorInfo(nodeID int, nodePath string) (*NUMANode, error) {
	var cpus []CPUInfo
	threadMap := make(map[string][]int) // Map thread_siblings_list string to CPU IDs

	// Traverse all CPU directories in this node
	entries, err := s.reader.ReadNodeDirectoryEntries(nodePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read NUMA node directory: %w", err)
	}

	for _, entry := range entries {
		entryPath := filepath.Join(nodePath, entry.Name())
		info, err := s.reader.StatEntry(entryPath)
		if err != nil {
			s.logger.Debug("failed to stat NUMA node directory entry", "entry", entry.Name(), "err", err)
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
