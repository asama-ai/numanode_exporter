package model

// CPUInfo represents a single CPU core with its topology information
type CPUInfo struct {
	ID             int    // Logical CPU ID
	CoreID         int    // Physical core ID
	SocketID       int    // Socket (physical package) ID
	ThreadSiblings string // Thread siblings list (e.g., "10-11" or "0,1")
}

// NUMANode represents a NUMA node with its associated resources
type NUMANode struct {
	ID      int       // NUMA node ID
	CPUs    []CPUInfo // All CPUs in this node
	Threads [][]int   // Groups of logical CPUs sharing the same physical core
}
