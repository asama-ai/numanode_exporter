package topology

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/asama-ai/numanode_exporter/internal/sysreader"
	"github.com/prometheus/procfs/sysfs"
)

// CPUInfo is a single CPU core with its topology (core, socket, thread siblings).
type CPUInfo struct {
	ID             int
	CoreID         int
	SocketID       int
	ThreadSiblings string
}

// NUMANode is a NUMA node with its CPU topology. Add resource-specific types (e.g. memory) for other metrics.
type NUMANode struct {
	ID   int
	CPUs []CPUInfo
}

// ProcessorTopologyBuilder builds processor (CPU) NUMA topology. Add similar interfaces for other resources.
type ProcessorTopologyBuilder interface {
	BuildNUMATopology() ([]*NUMANode, error)
}

// Builder builds processor NUMA topology from sysfs.
type Builder struct {
	reader *sysreader.Reader
	logger *slog.Logger
}

// NewBuilder creates a topology builder.
func NewBuilder(reader *sysreader.Reader, logger *slog.Logger) (*Builder, error) {
	if reader == nil {
		return nil, fmt.Errorf("reader cannot be nil")
	}
	if logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}
	return &Builder{reader: reader, logger: logger}, nil
}

// BuildNUMATopology collects NUMA topology for all nodes (processor/CPU view).
func (b *Builder) BuildNUMATopology() ([]*NUMANode, error) {
	cpus, cpuToNodeMap, err := b.reader.GetAllCPUsAndCPUToNodeMap()
	if err != nil {
		return nil, fmt.Errorf("failed to get CPUs and CPU→node mapping: %w", err)
	}

	nodeMap := make(map[int][]CPUInfo)
	for _, cpu := range cpus {
		cpuID, err := strconv.Atoi(cpu.Number())
		if err != nil {
			b.logger.Debug("failed to parse CPU number", "cpu", cpu.Number(), "err", err)
			continue
		}
		nodeID, exists := cpuToNodeMap[cpuID]
		if !exists {
			b.logger.Debug("CPU not in any NUMA node", "cpu", cpuID)
			continue
		}
		topo, err := b.reader.GetCPUTopology(cpu)
		if err != nil {
			b.logger.Debug("failed to get CPU topology", "cpu", cpuID, "err", err)
			continue
		}
		info, err := b.parseCPUInfo(cpuID, topo)
		if err != nil {
			b.logger.Debug("failed to parse CPU info", "cpu", cpuID, "err", err)
			continue
		}
		nodeMap[nodeID] = append(nodeMap[nodeID], info)
	}

	var numaNodes []*NUMANode
	for nodeID, cpus := range nodeMap {
		numaNodes = append(numaNodes, &NUMANode{ID: nodeID, CPUs: cpus})
	}
	if len(numaNodes) == 0 {
		return nil, fmt.Errorf("no numa nodes found")
	}
	return numaNodes, nil
}

func (b *Builder) parseCPUInfo(cpuID int, topo *sysfs.CPUTopology) (CPUInfo, error) {
	coreID, err := strconv.Atoi(topo.CoreID)
	if err != nil {
		return CPUInfo{}, fmt.Errorf("failed to parse core ID: %w", err)
	}
	socketID, err := strconv.Atoi(topo.PhysicalPackageID)
	if err != nil {
		return CPUInfo{}, fmt.Errorf("failed to parse socket ID: %w", err)
	}
	return CPUInfo{
		ID:             cpuID,
		CoreID:         coreID,
		SocketID:       socketID,
		ThreadSiblings: topo.ThreadSiblingsList,
	}, nil
}
