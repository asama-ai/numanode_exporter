package model

import (
	"fmt"
	"log/slog"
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

// NUMANode represents a NUMA node with its associated resources
type NUMANode struct {
	ID      int       // NUMA node ID
	CPUs    []CPUInfo // All CPUs in this node
	Threads [][]int   // Groups of logical CPUs sharing the same physical core
}

type Service struct {
	reader *NumaReader
	logger *slog.Logger
}

type NumaReader struct {
	BasePath string
}

// NewNumaReader creates a new NUMA reader instance
func NewNumaReader() *NumaReader {
	return &NumaReader{
		BasePath: sysfsNodeBasePath,
	}
}

// NewService creates a new service instance
func NewService(logger *slog.Logger) *Service {
	return &Service{
		reader: NewNumaReader(),
		logger: logger,
	}
}

// ReadNodeDirectories reads all NUMA node directories from /sys/devices/system/node
func (r *NumaReader) ReadNodeDirectories() ([]os.DirEntry, error) {
	return os.ReadDir(r.BasePath)
}

// ReadNodeDirectoryEntries reads entries from a specific NUMA node directory
func (r *NumaReader) ReadNodeDirectoryEntries(nodePath string) ([]os.DirEntry, error) {
	return os.ReadDir(nodePath)
}

// StatEntry gets file info for an entry (handles symlinks)
func (r *NumaReader) StatEntry(entryPath string) (os.FileInfo, error) {
	return os.Stat(entryPath)
}

// CollectTopology collects NUMA topology information for all nodes
func (s *Service) CollectNumaInfo() ([]*NUMANode, error) {
	var numaNodes []*NUMANode

	// Read all numa nodes from /sys/devices/system/node/
	nodeDirs, err := s.reader.ReadNodeDirectories()
	if err != nil {
		return nil, fmt.Errorf("failed to read NUMA nodes: %w", err)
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
		numaNode, err := s.collectProcessorInfo(nodeID, nodePath)
		if err != nil {
			s.logger.Debug("failed to collect processor info", "node", nodeID, "err", err)
			continue
		}

		if numaNode != nil {
			numaNodes = append(numaNodes, numaNode)
		}
	}

	if len(numaNodes) == 0 {
		return nil, fmt.Errorf("no NUMA nodes found")
	}

	return numaNodes, nil
}
