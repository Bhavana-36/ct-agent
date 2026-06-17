package collectors

import (
	"log"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v4/cpu"
)

type CPUCollector struct {
	localHosts  []string
	remoteHosts []RemoteHost
	desc        *prometheus.Desc
}

func NewCPUCollector(localHosts []string, remoteHosts []RemoteHost) *CPUCollector {

	return &CPUCollector{
		localHosts:  localHosts,
		remoteHosts: remoteHosts,
		desc: prometheus.NewDesc(
			"ct_cpu_seconds_total",
			"Seconds the CPUs spent in each mode",
			[]string{"cpu", "mode", "host", "source"},
			nil,
		),
	}
}

func (c *CPUCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

func (c *CPUCollector) collectLocal(ch chan<- prometheus.Metric) {

	for _, host := range c.localHosts {

		times, err := cpu.Times(true)
		if err != nil {
			log.Println("Local CPU error:", err)
			continue
		}

		for i, t := range times {

			cpuLabel := strconv.Itoa(i)
			irq := t.Irq + t.Softirq
			other := t.Nice + t.Steal + t.Guest + t.GuestNice

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				t.User,
				cpuLabel,
				"user",
				host,
				"local",
			)

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				t.System,
				cpuLabel,
				"system",
				host,
				"local",
			)

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				t.Idle,
				cpuLabel,
				"idle",
				host,
				"local",
			)
			ch <- prometheus.MustNewConstMetric(
    c.desc,
    prometheus.GaugeValue,
    t.Iowait,
    cpuLabel,
    "iowait",
    host,
    "local",
)

ch <- prometheus.MustNewConstMetric(
	c.desc,
	prometheus.GaugeValue,
	irq,
	cpuLabel,
	"irq",
	host,
	"local",
)

ch <- prometheus.MustNewConstMetric(
	c.desc,
	prometheus.GaugeValue,
	other,
	cpuLabel,
	"other",
	host,
	"local",
)
		}
	}
}

type RawCPUMetric struct {
	CPU    string
	User   float64
	System float64
	Idle   float64
	IOWait float64
	IRQ    float64
	Other  float64
}

func parseRawCPUCounters(output string) []RawCPUMetric {

	var metrics []RawCPUMetric

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "Name") ||
			strings.HasPrefix(line, "----") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 4 {
			continue
		}

		user, err1 := strconv.ParseFloat(fields[1], 64)
		system, err2 := strconv.ParseFloat(fields[2], 64)
		idle, err3 := strconv.ParseFloat(fields[3], 64)

		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}

		metrics = append(metrics, RawCPUMetric{
	CPU:    fields[0],
	User:   user / 10000000.0,
	System: system / 10000000.0,
	Idle:   idle / 10000000.0,
	IOWait: 0,
	IRQ:    0,
	Other:  0,
})
	}

	return metrics
}

func parseLinuxCPUCounters(output string) []RawCPUMetric {

	var metrics []RawCPUMetric

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if !strings.HasPrefix(line, "cpu") ||
			strings.HasPrefix(line, "cpu ") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 8 {
			continue
		}

		user, _ := strconv.ParseFloat(fields[1], 64)
		nice, _ := strconv.ParseFloat(fields[2], 64)
		system, _ := strconv.ParseFloat(fields[3], 64)
		idle, _ := strconv.ParseFloat(fields[4], 64)
		iowait, _ := strconv.ParseFloat(fields[5], 64)
		irq, _ := strconv.ParseFloat(fields[6], 64)
		softirq, _ := strconv.ParseFloat(fields[7], 64)

		var steal float64

		if len(fields) > 8 {
			steal, _ = strconv.ParseFloat(fields[8], 64)
		}

		metrics = append(metrics, RawCPUMetric{
			CPU:    strings.TrimPrefix(fields[0], "cpu"),
			User:   user,
			System: system,
			Idle:   idle,
			IOWait: iowait,
			IRQ:    irq + softirq,
			Other:  nice + steal,
		})
	}

	return metrics
}

func (c *CPUCollector) getRemoteWindowsCPUCounters(host RemoteHost) []RawCPUMetric {

	cmd := `wmic path Win32_PerfRawData_PerfOS_Processor get Name,PercentUserTime,PercentPrivilegedTime,PercentIdleTime`

	output, err := ExecuteCommand(
		host.Host,
		host.Username,
		host.Password,
		cmd,
	)

	if err != nil {
		log.Println("Remote CPU error:", err)
		return nil
	}

	return parseRawCPUCounters(output)
}

func (c *CPUCollector) getRemoteLinuxCPUCounters(host RemoteHost) []RawCPUMetric {

	cmd := "cat /proc/stat"

	output, err := ExecuteCommand(
		host.Host,
		host.Username,
		host.Password,
		cmd,
	)

	if err != nil {
		log.Println("Linux CPU error:", err)
		return nil
	}

	return parseLinuxCPUCounters(output)
}

func (c *CPUCollector) getRemoteCPUCounters(host RemoteHost) []RawCPUMetric {

	switch strings.ToLower(host.OSType) {

	case "windows":
		return c.getRemoteWindowsCPUCounters(host)

	case "linux":
		return c.getRemoteLinuxCPUCounters(host)

	default:
		log.Printf(
			"Unsupported OS for host %s : %s",
			host.Host,
			host.OSType,
		)
		return nil
	}
}

func (c *CPUCollector) Collect(ch chan<- prometheus.Metric) {

	// LOCAL
	c.collectLocal(ch)

	// REMOTE
	for _, host := range c.remoteHosts {

		metrics := c.getRemoteCPUCounters(host)
		log.Printf(
	"Collecting CPU metrics from host=%s os=%s",
	host.Host,
	host.OSType,
)

		for _, m := range metrics {

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				m.User,
				m.CPU,
				"user",
				host.Host,
				"remote",
			)

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				m.System,
				m.CPU,
				"system",
				host.Host,
				"remote",
			)

			ch <- prometheus.MustNewConstMetric(
				c.desc,
				prometheus.GaugeValue,
				m.Idle,
				m.CPU,
				"idle",
				host.Host,
				"remote",
			)
			ch <- prometheus.MustNewConstMetric(
	c.desc,
	prometheus.GaugeValue,
	m.IOWait,
	m.CPU,
	"iowait",
	host.Host,
	"remote",
)

ch <- prometheus.MustNewConstMetric(
	c.desc,
	prometheus.GaugeValue,
	m.IRQ,
	m.CPU,
	"irq",
	host.Host,
	"remote",
)

ch <- prometheus.MustNewConstMetric(
	c.desc,
	prometheus.GaugeValue,
	m.Other,
	m.CPU,
	"other",
	host.Host,
	"remote",
)
		}
	}
}