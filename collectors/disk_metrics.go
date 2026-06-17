package collectors

import (
	"log"
	"strconv"
	"strings"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v4/disk"
)

type DiskCollector struct {
	localHosts  []string
	remoteHosts []RemoteHost
	sizeDesc *prometheus.Desc
	freeDesc *prometheus.Desc
}

func NewDiskCollector(
	localHosts []string,
	remoteHosts []RemoteHost,
) *DiskCollector {

	return &DiskCollector{
		localHosts:  localHosts,
		remoteHosts: remoteHosts,

		sizeDesc: prometheus.NewDesc(
			"ct_filesystem_size_bytes",
			"Filesystem size in bytes",
			[]string{"device", "host", "source"},
			nil,
		),

		freeDesc: prometheus.NewDesc(
			"ct_filesystem_free_bytes",
			"Filesystem free bytes",
			[]string{"device", "host", "source"},
			nil,
		),
	}
}

func (d *DiskCollector) Describe(
	ch chan<- *prometheus.Desc,
) {
	ch <- d.sizeDesc
	ch <- d.freeDesc
}

//
// LOCAL DISK
//

func (d *DiskCollector) collectLocal(
	ch chan<- prometheus.Metric,
) {

	partitions, err := disk.Partitions(false)
	if err != nil {
		log.Println("Local disk error:", err)
		return
	}

	for _, host := range d.localHosts {

		for _, p := range partitions {

			usage, err := disk.Usage(p.Mountpoint)
			if err != nil {
				continue
			}

			ch <- prometheus.MustNewConstMetric(
				d.sizeDesc,
				prometheus.GaugeValue,
				float64(usage.Total),
				p.Mountpoint,
				host,
				"local",
			)

			ch <- prometheus.MustNewConstMetric(
				d.freeDesc,
				prometheus.GaugeValue,
				float64(usage.Free),
				p.Mountpoint,
				host,
				"local",
			)
		}
	}
}

// REMOTE DISK

type DiskMetric struct {
	Device string
	Size   float64
	Free   float64
}

func parseDiskOutput(
	output string,
) []DiskMetric {

	var metrics []DiskMetric

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "DeviceID") ||
			strings.HasPrefix(line, "--------") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 3 {
			continue
		}

		device := fields[0]

		free, err1 := strconv.ParseFloat(
			fields[1],
			64,
		)

		size, err2 := strconv.ParseFloat(
			fields[2],
			64,
		)

		if err1 != nil || err2 != nil {
			continue
		}

		metrics = append(
			metrics,
			DiskMetric{
				Device: device,
				Size:   size,
				Free:   free,
			},
		)
	}

	return metrics
}

func (d *DiskCollector) collectRemote(
	ch chan<- prometheus.Metric,
) {

	for _, host := range d.remoteHosts {

		cmd := `wmic logicaldisk get DeviceID,FreeSpace,Size`

		output, err := ExecuteCommand(
			host.Host,
			host.Username,
			host.Password,
			cmd,
		)

		if err != nil {

			log.Println(
				"Disk Collection Error:",
				host.Host,
				err,
			)

			continue
		}

		metrics := parseDiskOutput(
			output,
		)

		for _, m := range metrics {

			ch <- prometheus.MustNewConstMetric(
				d.sizeDesc,
				prometheus.GaugeValue,
				m.Size,
				m.Device,
				host.Host,
				"remote",
			)

			ch <- prometheus.MustNewConstMetric(
				d.freeDesc,
				prometheus.GaugeValue,
				m.Free,
				m.Device,
				host.Host,
				"remote",
			)
		}
	}
}
// MAIN COLLECT
func (d *DiskCollector) Collect(
	ch chan<- prometheus.Metric,
) {

	d.collectLocal(ch)
	d.collectRemote(ch)
}