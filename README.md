# numanode_exporter
Prometheus exporter for NUMA node topology metrics, written in Go. This exporter reads CPU topology information from `/sys/devices/system/node/` and exposes metrics showing the relationship between processors (sockets), NUMA nodes, and CPU cores.

## Installation and Usage
The `numanode_exporter` listens on HTTP port 9101 by default. See the `--help` output for more options.

## Collectors

Collectors are enabled by providing a `--collector.<name>` flag.
Collectors that are enabled by default can be disabled by providing a `--no-collector.<name>` flag.
To enable only some specific collector(s), use `--collector.disable-defaults --collector.<name> ...`.

### Enabled by default
Name     | Description
---------|-------------
topology | Exposes CPU topology metrics showing processor (socket), numa node, and CPU core relationships

## Metrics

### numanode_topology_cpu_core
A gauge metric (value always 1) that indicates the topology relationship between:
- `processor`: The physical processor (socket) ID
- `numanode`: The NUMA node ID
- `cpucore`: The CPU core ID

Example:
```
numanode_topology_cpu_core{cpucore="0",numanode="0",processor="0"} 1
numanode_topology_cpu_core{cpucore="1",numanode="0",processor="0"} 1
numanode_topology_cpu_core{cpucore="2",numanode="1",processor="1"} 1
```

This metric helps visualize which CPU cores belong to which NUMA nodes and which physical processors (sockets).

## How it works

The exporter:
1. Reads `/sys/devices/system/node/` to discover all NUMA nodes
2. For each node, discovers CPU cores (from `cpulist` file or by scanning `cpu*` directories)
3. For each CPU core, reads `/sys/devices/system/node/nodeX/cpuY/topology/physical_package_id` to get the processor (socket) ID
   - Falls back to `/sys/devices/system/cpu/cpuY/topology/physical_package_id` if the node-specific path doesn't exist
4. Exposes metrics with labels: processor, numanode, cpucore

## Building

```bash
make build
```

Or manually:
```bash
go mod tidy
go build -o numanode_exporter numanode_exporter.go
```

## Running

```bash
./numanode_exporter
```

The exporter will start on port 9101 by default. Access metrics at `http://localhost:9101/metrics`.

## Contributing
The code structure follows similar patterns to other Prometheus exporters, making it easy to add new collectors.
