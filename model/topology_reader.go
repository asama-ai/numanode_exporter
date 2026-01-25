package model

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	sysfsNodeBasePath  = "/sys/devices/system/node"
	topologyDir        = "topology"
	socketIDFile       = "physical_package_id"
	coreIDFile         = "core_id"
	threadSiblingsFile = "thread_siblings_list"
)

// TopologyReader handles reading topology data from /sys/devices/system/node
type TopologyReader struct {
	BasePath string
}

// NewTopologyReader creates a new topology reader instance
func NewTopologyReader() *TopologyReader {
	return &TopologyReader{
		BasePath: sysfsNodeBasePath,
	}
}

// ReadNodeDirectories reads all NUMA node directories from /sys/devices/system/node
func (r *TopologyReader) ReadNodeDirectories() ([]os.DirEntry, error) {
	return os.ReadDir(r.BasePath)
}

// ReadCPUInfo reads CPU topology information from /sys/devices/system/node
func (r *TopologyReader) ReadCPUInfo(nodeID, cpuID int) (*CPUInfo, error) {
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
func (r *TopologyReader) ReadThreadSiblings(nodeID, cpuID int) (string, error) {
	cpuPath := filepath.Join(r.BasePath, fmt.Sprintf("node%d/cpu%d", nodeID, cpuID))
	threadSiblingsPath := filepath.Join(cpuPath, topologyDir, threadSiblingsFile)

	data, err := os.ReadFile(threadSiblingsPath)
	if err != nil {
		return "", fmt.Errorf("failed to read thread_siblings_list: %w", err)
	}

	return strings.TrimSpace(string(data)), nil
}

// ReadNodeDirectoryEntries reads entries from a specific NUMA node directory
func (r *TopologyReader) ReadNodeDirectoryEntries(nodePath string) ([]os.DirEntry, error) {
	return os.ReadDir(nodePath)
}

// StatEntry gets file info for an entry (handles symlinks)
func (r *TopologyReader) StatEntry(entryPath string) (os.FileInfo, error) {
	return os.Stat(entryPath)
}
