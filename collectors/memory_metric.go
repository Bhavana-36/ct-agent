// package collectors

// import (
// 	"log"
// 	"strconv"
// 	"strings"

// 	"github.com/prometheus/client_golang/prometheus"
// 	"github.com/shirou/gopsutil/v4/mem"
// )

// type MemoryCollector struct {
// 	localHosts  []string
// 	remoteHosts []RemoteHost

// 	// descriptors (ONLY ct_)
// 	memTotal       *prometheus.Desc
// 	memFree        *prometheus.Desc
// 	memUsed        *prometheus.Desc
// 	memCached      *prometheus.Desc
// 	memBuffers     *prometheus.Desc
// 	memReclaimable *prometheus.Desc

// 	swapTotal *prometheus.Desc
// 	swapFree  *prometheus.Desc
// }

// func NewMemoryCollector(localHosts []string, remoteHosts []RemoteHost) *MemoryCollector {

// 	return &MemoryCollector{
// 		localHosts:  localHosts,
// 		remoteHosts: remoteHosts,

// 		memTotal: prometheus.NewDesc(
// 			"ct_memory_MemTotal_bytes",
// 			"Total system memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		memFree: prometheus.NewDesc(
// 			"ct_memory_MemFree_bytes",
// 			"Free system memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		memUsed: prometheus.NewDesc(
// 			"ct_memory_MemUsed_bytes",
// 			"Used memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		memCached: prometheus.NewDesc(
// 			"ct_memory_Cached_bytes",
// 			"Cached memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		memBuffers: prometheus.NewDesc(
// 			"ct_memory_Buffers_bytes",
// 			"Buffer memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		memReclaimable: prometheus.NewDesc(
// 			"ct_memory_SReclaimable_bytes",
// 			"Reclaimable memory",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		swapTotal: prometheus.NewDesc(
// 			"ct_memory_SwapTotal_bytes",
// 			"Swap total",
// 			[]string{"host", "source"},
// 			nil,
// 		),

// 		swapFree: prometheus.NewDesc(
// 			"ct_memory_SwapFree_bytes",
// 			"Swap free",
// 			[]string{"host", "source"},
// 			nil,
// 		),
// 	}
// }

// func (m *MemoryCollector) Describe(ch chan<- *prometheus.Desc) {
// 	ch <- m.memTotal
// 	ch <- m.memFree
// 	ch <- m.memUsed
// 	ch <- m.memCached
// 	ch <- m.memBuffers
// 	ch <- m.memReclaimable
// 	ch <- m.swapTotal
// 	ch <- m.swapFree
// }

// // LOCAL MEMORY
// func (m *MemoryCollector) collectLocal(ch chan<- prometheus.Metric) {

// 	for _, host := range m.localHosts {

// 		vm, err := mem.VirtualMemory()
// 		if err != nil {
// 			log.Println("local memory error:", err)
// 			continue
// 		}

// 		swap, _ := mem.SwapMemory()

// 		ch <- prometheus.MustNewConstMetric(m.memTotal, prometheus.GaugeValue, float64(vm.Total), host, "local")
// 		ch <- prometheus.MustNewConstMetric(m.memFree, prometheus.GaugeValue, float64(vm.Free), host, "local")
// 		ch <- prometheus.MustNewConstMetric(m.memUsed, prometheus.GaugeValue, float64(vm.Used), host, "local")
// 		ch <- prometheus.MustNewConstMetric(m.memCached, prometheus.GaugeValue, float64(vm.Cached), host, "local")

// 		// Linux only (fallback 0)
// 		ch <- prometheus.MustNewConstMetric(m.memBuffers, prometheus.GaugeValue, 0, host, "local")
// 		ch <- prometheus.MustNewConstMetric(m.memReclaimable, prometheus.GaugeValue, 0, host, "local")

// 		ch <- prometheus.MustNewConstMetric(m.swapTotal, prometheus.GaugeValue, float64(swap.Total), host, "local")
// 		ch <- prometheus.MustNewConstMetric(m.swapFree, prometheus.GaugeValue, float64(swap.Free), host, "local")
// 	}
// }

// // REMOTE HELPERS
// func parseWMIC(output, key string) float64 {

// 	lines := strings.Split(output, "\n")

// 	for _, line := range lines {

// 		line = strings.TrimSpace(line)

// 		if strings.HasPrefix(line, key+"=") {
// 			val := strings.TrimPrefix(line, key+"=")
// 			f, _ := strconv.ParseFloat(strings.TrimSpace(val), 64)
// 			return f
// 		}
// 	}

// 	return 0
// }

// // REMOTE MEMORY
// func (m *MemoryCollector) collectRemote(ch chan<- prometheus.Metric) {

// 	for _, host := range m.remoteHosts {

// 		output, err := ExecuteCommand(
// 			host.Host,
// 			host.Username,
// 			host.Password,
// 			"wmic OS get TotalVisibleMemorySize,FreePhysicalMemory /Value",
// 		)

// 		if err != nil {
// 			continue
// 		}

// 		totalKB := parseWMIC(output, "TotalVisibleMemorySize")
// 		freeKB := parseWMIC(output, "FreePhysicalMemory")

// 		totalBytes := totalKB * 1024
// 		freeBytes := freeKB * 1024
// 		usedBytes := totalBytes - freeBytes

// 		ch <- prometheus.MustNewConstMetric(m.memTotal, prometheus.GaugeValue, totalBytes, host.Host, "remote")
// 		ch <- prometheus.MustNewConstMetric(m.memFree, prometheus.GaugeValue, freeBytes, host.Host, "remote")
// 		ch <- prometheus.MustNewConstMetric(m.memUsed, prometheus.GaugeValue, usedBytes, host.Host, "remote")

// 		ch <- prometheus.MustNewConstMetric(m.memCached, prometheus.GaugeValue, 0, host.Host, "remote")
// 		ch <- prometheus.MustNewConstMetric(m.memBuffers, prometheus.GaugeValue, 0, host.Host, "remote")
// 		ch <- prometheus.MustNewConstMetric(m.memReclaimable, prometheus.GaugeValue, 0, host.Host, "remote")

// 		swapOut, err := ExecuteCommand(
// 			host.Host,
// 			host.Username,
// 			host.Password,
// 			"wmic pagefile get AllocatedBaseSize,CurrentUsage /Value",
// 		)

// 		if err == nil {

// 			allocatedMB := parseWMIC(swapOut, "AllocatedBaseSize")
// 			usedMB := parseWMIC(swapOut, "CurrentUsage")

// 			swapTotalBytes := allocatedMB * 1024 * 1024
// 			swapFreeBytes := (allocatedMB - usedMB) * 1024 * 1024

// 			ch <- prometheus.MustNewConstMetric(m.swapTotal, prometheus.GaugeValue, swapTotalBytes, host.Host, "remote")
// 			ch <- prometheus.MustNewConstMetric(m.swapFree, prometheus.GaugeValue, swapFreeBytes, host.Host, "remote")
// 		}
// 	}
// }

// // MAIN COLLECTOR
// func (m *MemoryCollector) Collect(ch chan<- prometheus.Metric) {

// 	m.collectLocal(ch)
// 	m.collectRemote(ch)
// }
package collectors

import (
	"log"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v4/mem"
)

type MemoryCollector struct {
	localHosts  []string
	remoteHosts []RemoteHost

	memTotal       *prometheus.Desc
	memFree        *prometheus.Desc
	memUsed        *prometheus.Desc
	memCached      *prometheus.Desc
	memBuffers     *prometheus.Desc
	memReclaimable *prometheus.Desc

	swapTotal *prometheus.Desc
	swapFree  *prometheus.Desc
}

func NewMemoryCollector(localHosts []string, remoteHosts []RemoteHost) *MemoryCollector {
	return &MemoryCollector{
		localHosts:  localHosts,
		remoteHosts: remoteHosts,

		memTotal: prometheus.NewDesc(
			"ct_memory_MemTotal_bytes",
			"Total system memory",
			[]string{"host", "source"},
			nil,
		),

		memFree: prometheus.NewDesc(
			"ct_memory_MemFree_bytes",
			"Free system memory",
			[]string{"host", "source"},
			nil,
		),

		memUsed: prometheus.NewDesc(
			"ct_memory_MemUsed_bytes",
			"Used memory",
			[]string{"host", "source"},
			nil,
		),

		memCached: prometheus.NewDesc(
			"ct_memory_Cached_bytes",
			"Cached memory",
			[]string{"host", "source"},
			nil,
		),

		memBuffers: prometheus.NewDesc(
			"ct_memory_Buffers_bytes",
			"Buffer memory",
			[]string{"host", "source"},
			nil,
		),

		memReclaimable: prometheus.NewDesc(
			"ct_memory_SReclaimable_bytes",
			"Reclaimable memory",
			[]string{"host", "source"},
			nil,
		),

		swapTotal: prometheus.NewDesc(
			"ct_memory_SwapTotal_bytes",
			"Swap total",
			[]string{"host", "source"},
			nil,
		),

		swapFree: prometheus.NewDesc(
			"ct_memory_SwapFree_bytes",
			"Swap free",
			[]string{"host", "source"},
			nil,
		),
	}
}

func (m *MemoryCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- m.memTotal
	ch <- m.memFree
	ch <- m.memUsed
	ch <- m.memCached
	ch <- m.memBuffers
	ch <- m.memReclaimable
	ch <- m.swapTotal
	ch <- m.swapFree
}

//
// ==========================
// LOCAL MEMORY (Linux only)
// ==========================
//
func (m *MemoryCollector) collectLocal(ch chan<- prometheus.Metric) {

	for _, host := range m.localHosts {

		vm, err := mem.VirtualMemory()
		if err != nil {
			log.Println("local memory error:", err)
			continue
		}

		swap, _ := mem.SwapMemory()

		ch <- prometheus.MustNewConstMetric(m.memTotal, prometheus.GaugeValue, float64(vm.Total), host, "local")
		ch <- prometheus.MustNewConstMetric(m.memFree, prometheus.GaugeValue, float64(vm.Free), host, "local")
		ch <- prometheus.MustNewConstMetric(m.memUsed, prometheus.GaugeValue, float64(vm.Used), host, "local")
		ch <- prometheus.MustNewConstMetric(m.memCached, prometheus.GaugeValue, float64(vm.Cached), host, "local")

		ch <- prometheus.MustNewConstMetric(m.memBuffers, prometheus.GaugeValue, 0, host, "local")
		ch <- prometheus.MustNewConstMetric(m.memReclaimable, prometheus.GaugeValue, 0, host, "local")

		ch <- prometheus.MustNewConstMetric(m.swapTotal, prometheus.GaugeValue, float64(swap.Total), host, "local")
		ch <- prometheus.MustNewConstMetric(m.swapFree, prometheus.GaugeValue, float64(swap.Free), host, "local")
	}
}

//
// ==========================
// REMOTE MEMORY (Windows + Linux)
// ==========================
//
func (m *MemoryCollector) collectRemote(ch chan<- prometheus.Metric) {

	for _, host := range m.remoteHosts {

		//
		// ==========================
		// LINUX REMOTE (NEW)
		// ==========================
		//
		if host.OSType == "linux" {

			output, err := ExecuteCommand(
				host.Host,
				host.Username,
				host.Password,
				"cat /proc/meminfo",
			)

			if err != nil {
				log.Println("linux memory error:", err)
				continue
			}

			memInfo := parseProcMemInfo(output)

			total := memInfo["MemTotal"]
			free := memInfo["MemFree"]
			available := memInfo["MemAvailable"]
			swapTotal := memInfo["SwapTotal"]
			swapFree := memInfo["SwapFree"]

			used := total - available

			ch <- prometheus.MustNewConstMetric(m.memTotal, prometheus.GaugeValue, total, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.memFree, prometheus.GaugeValue, free, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.memUsed, prometheus.GaugeValue, used, host.Host, "remote")

			ch <- prometheus.MustNewConstMetric(m.memCached, prometheus.GaugeValue, 0, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.memBuffers, prometheus.GaugeValue, 0, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.memReclaimable, prometheus.GaugeValue, 0, host.Host, "remote")

			ch <- prometheus.MustNewConstMetric(m.swapTotal, prometheus.GaugeValue, swapTotal, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.swapFree, prometheus.GaugeValue, swapFree, host.Host, "remote")

			continue
		}

		//
		// ==========================
		// WINDOWS REMOTE (existing)
		// ==========================
		//
		output, err := ExecuteCommand(
			host.Host,
			host.Username,
			host.Password,
			"wmic OS get TotalVisibleMemorySize,FreePhysicalMemory /Value",
		)

		if err != nil {
			continue
		}

		totalKB := parseWMIC(output, "TotalVisibleMemorySize")
		freeKB := parseWMIC(output, "FreePhysicalMemory")

		totalBytes := totalKB * 1024
		freeBytes := freeKB * 1024
		usedBytes := totalBytes - freeBytes

		ch <- prometheus.MustNewConstMetric(m.memTotal, prometheus.GaugeValue, totalBytes, host.Host, "remote")
		ch <- prometheus.MustNewConstMetric(m.memFree, prometheus.GaugeValue, freeBytes, host.Host, "remote")
		ch <- prometheus.MustNewConstMetric(m.memUsed, prometheus.GaugeValue, usedBytes, host.Host, "remote")

		ch <- prometheus.MustNewConstMetric(m.memCached, prometheus.GaugeValue, 0, host.Host, "remote")
		ch <- prometheus.MustNewConstMetric(m.memBuffers, prometheus.GaugeValue, 0, host.Host, "remote")
		ch <- prometheus.MustNewConstMetric(m.memReclaimable, prometheus.GaugeValue, 0, host.Host, "remote")

		swapOut, err := ExecuteCommand(
			host.Host,
			host.Username,
			host.Password,
			"wmic pagefile get AllocatedBaseSize,CurrentUsage /Value",
		)

		if err == nil {

			allocatedMB := parseWMIC(swapOut, "AllocatedBaseSize")
			usedMB := parseWMIC(swapOut, "CurrentUsage")

			swapTotalBytes := allocatedMB * 1024 * 1024
			swapFreeBytes := (allocatedMB - usedMB) * 1024 * 1024

			ch <- prometheus.MustNewConstMetric(m.swapTotal, prometheus.GaugeValue, swapTotalBytes, host.Host, "remote")
			ch <- prometheus.MustNewConstMetric(m.swapFree, prometheus.GaugeValue, swapFreeBytes, host.Host, "remote")
		}
	}
}

//
// ==========================
// MAIN COLLECTOR
// ==========================
//
func (m *MemoryCollector) Collect(ch chan<- prometheus.Metric) {
	m.collectLocal(ch)
	m.collectRemote(ch)
}

//
// ==========================
// HELPERS
// ==========================
//
func parseWMIC(output, key string) float64 {

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, key+"=") {
			val := strings.TrimPrefix(line, key+"=")
			f, _ := strconv.ParseFloat(strings.TrimSpace(val), 64)
			return f
		}
	}

	return 0
}

func parseProcMemInfo(output string) map[string]float64 {

	result := make(map[string]float64)

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		val, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			continue
		}

		result[key] = val * 1024 // KB → bytes
	}

	return result
}