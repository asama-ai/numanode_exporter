package topology

import (
	"testing"
)

func TestNUMANodeStructure(t *testing.T) {
	node := &NUMANode{
		ID: 0,
		CPUs: []CPUInfo{
			{ID: 0, CoreID: 0, SocketID: 0, ThreadSiblings: "0-1"},
		},
	}
	if node.ID != 0 {
		t.Errorf("expected node ID 0, got %d", node.ID)
	}
	if len(node.CPUs) != 1 {
		t.Errorf("expected 1 CPU, got %d", len(node.CPUs))
	}
}

func TestCPUInfoStructure(t *testing.T) {
	cpu := CPUInfo{ID: 0, CoreID: 5, SocketID: 1, ThreadSiblings: "0-1"}
	if cpu.ID != 0 || cpu.CoreID != 5 || cpu.SocketID != 1 || cpu.ThreadSiblings != "0-1" {
		t.Errorf("CPUInfo fields mismatch: %+v", cpu)
	}
}

func TestNUMANodeWithMultipleCPUs(t *testing.T) {
	node := &NUMANode{
		ID: 1,
		CPUs: []CPUInfo{
			{ID: 2, CoreID: 1, SocketID: 1, ThreadSiblings: "2-3"},
			{ID: 3, CoreID: 1, SocketID: 1, ThreadSiblings: "2-3"},
			{ID: 4, CoreID: 2, SocketID: 1, ThreadSiblings: "4-5"},
		},
	}
	if len(node.CPUs) != 3 {
		t.Errorf("expected 3 CPUs, got %d", len(node.CPUs))
	}
}
