// package collectors

// import (
// 	"log"
// 	"strconv"
// 	"strings"
// 	"github.com/prometheus/client_golang/prometheus"
// 	netio "github.com/shirou/gopsutil/v4/net"
// )

// type NetworkCollector struct {
// 	localHosts  []string
// 	remoteHosts []RemoteHost

// 	rxDesc *prometheus.Desc
// 	txDesc *prometheus.Desc
// }

// func NewNetworkCollector(
// 	localHosts []string,
// 	remoteHosts []RemoteHost,
// ) *NetworkCollector {

// 	return &NetworkCollector{
// 		localHosts:  localHosts,
// 		remoteHosts: remoteHosts,

// 		rxDesc: prometheus.NewDesc(
// 			"ct_network_receive_bytes_total",
// 			"Network received bytes",
// 			[]string{"device", "host", "source"},
// 			nil,
// 		),

// 		txDesc: prometheus.NewDesc(
// 			"ct_network_transmit_bytes_total",
// 			"Network transmitted bytes",
// 			[]string{"device", "host", "source"},
// 			nil,
// 		),
// 	}
// }

// func (n *NetworkCollector) Describe(ch chan<- *prometheus.Desc) {
// 	ch <- n.rxDesc
// 	ch <- n.txDesc
// }

// //LOCAL NETWORK
// func (n *NetworkCollector) collectLocal(
// 	ch chan<- prometheus.Metric,
// ) {

// 	stats, err := netio.IOCounters(true)
// 	if err != nil {
// 		log.Println("Local network error:", err)
// 		return
// 	}

// 	for _, host := range n.localHosts {

// 		for _, s := range stats {

// 			ch <- prometheus.MustNewConstMetric(
// 				n.rxDesc,
// 				prometheus.CounterValue,
// 				float64(s.BytesRecv),
// 				s.Name,
// 				host,
// 				"local",
// 			)

// 			ch <- prometheus.MustNewConstMetric(
// 				n.txDesc,
// 				prometheus.CounterValue,
// 				float64(s.BytesSent),
// 				s.Name,
// 				host,
// 				"local",
// 			)
// 		}
// 	}
// }

// //REMOTE NETWORK
// type NetworkMetric struct {
// 	Device        string
// 	ReceiveBytes  float64
// 	TransmitBytes float64
// }

// func parseNetworkStats(output string) []NetworkMetric {

// 	var metrics []NetworkMetric

// 	lines := strings.Split(output, "\n")

// 	for _, line := range lines {

// 		line = strings.TrimSpace(line)

// 		if line == "" ||
// 			strings.HasPrefix(line, "Name") ||
// 			strings.HasPrefix(line, "----") {
// 			continue
// 		}

// 		fields := strings.Fields(line)

// 		if len(fields) < 3 {
// 			continue
// 		}

// 		rx, err1 := strconv.ParseFloat(fields[0], 64)
// 		tx, err2 := strconv.ParseFloat(fields[1], 64)

// 		if err1 != nil || err2 != nil {
// 			continue
// 		}

// 		device := strings.Join(fields[2:], " ")

// 		metrics = append(metrics, NetworkMetric{
// 			Device:        device,
// 			ReceiveBytes:  rx,
// 			TransmitBytes: tx,
// 		})
// 	}

// 	return metrics
// }

// func (n *NetworkCollector) collectRemote(
// 	ch chan<- prometheus.Metric,
// ) {

// 	for _, host := range n.remoteHosts {

// 		cmd := `powershell "Get-NetAdapterStatistics | Select ReceivedBytes,SentBytes,Name"`

// 		output, err := ExecuteCommand(
// 			host.Host,
// 			host.Username,
// 			host.Password,
// 			cmd,
// 		)

// 		if err != nil {

// 			log.Println(
// 				"Network Collection Error:",
// 				host.Host,
// 				err,
// 			)

// 			continue
// 		}

// 		metrics := parseNetworkStats(output)

// 		for _, m := range metrics {

// 			ch <- prometheus.MustNewConstMetric(
// 				n.rxDesc,
// 				prometheus.CounterValue,
// 				m.ReceiveBytes,
// 				m.Device,
// 				host.Host,
// 				"remote",
// 			)

// 			ch <- prometheus.MustNewConstMetric(
// 				n.txDesc,
// 				prometheus.CounterValue,
// 				m.TransmitBytes,
// 				m.Device,
// 				host.Host,
// 				"remote",
// 			)
// 		}
// 	}
// }

// //MAIN COLLECT
// func (n *NetworkCollector) Collect(
// 	ch chan<- prometheus.Metric,
// ) {
// 	n.collectLocal(ch)
// 	n.collectRemote(ch)
// }


package collectors

import (
	"log"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	netio "github.com/shirou/gopsutil/v4/net"
)

type NetworkCollector struct {
	localHosts  []string
	remoteHosts []RemoteHost

	rxDesc *prometheus.Desc
	txDesc *prometheus.Desc
}

func NewNetworkCollector(
	localHosts []string,
	remoteHosts []RemoteHost,
) *NetworkCollector {

	return &NetworkCollector{
		localHosts:  localHosts,
		remoteHosts: remoteHosts,

		rxDesc: prometheus.NewDesc(
			"ct_network_receive_bytes_total",
			"Network received bytes",
			[]string{"device", "host", "source"},
			nil,
		),

		txDesc: prometheus.NewDesc(
			"ct_network_transmit_bytes_total",
			"Network transmitted bytes",
			[]string{"device", "host", "source"},
			nil,
		),
	}
}

func (n *NetworkCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- n.rxDesc
	ch <- n.txDesc
}

//
// ======================
// LOCAL LINUX
// ======================
//
func (n *NetworkCollector) collectLocal(ch chan<- prometheus.Metric) {

	stats, err := netio.IOCounters(true)
	if err != nil {
		log.Println("Local network error:", err)
		return
	}

	for _, host := range n.localHosts {

		for _, s := range stats {

			ch <- prometheus.MustNewConstMetric(
				n.rxDesc,
				prometheus.CounterValue,
				float64(s.BytesRecv),
				s.Name,
				host,
				"local",
			)

			ch <- prometheus.MustNewConstMetric(
				n.txDesc,
				prometheus.CounterValue,
				float64(s.BytesSent),
				s.Name,
				host,
				"local",
			)
		}
	}
}

//
// ======================
// REMOTE NETWORK (MAIN)
// ======================
//
func (n *NetworkCollector) collectRemote(ch chan<- prometheus.Metric) {

	for _, host := range n.remoteHosts {

		//
		// ======================
		// LINUX REMOTE (NEW)
		// ======================
		//
		if host.OSType == "linux" {

			output, err := ExecuteCommand(
				host.Host,
				host.Username,
				host.Password,
				"cat /proc/net/dev",
			)

			if err != nil {
				log.Println("Linux network error:", err)
				continue
			}

			metrics := parseLinuxNetwork(output)

			for _, m := range metrics {

				ch <- prometheus.MustNewConstMetric(
					n.rxDesc,
					prometheus.CounterValue,
					m.ReceiveBytes,
					m.Device,
					host.Host,
					"remote",
				)

				ch <- prometheus.MustNewConstMetric(
					n.txDesc,
					prometheus.CounterValue,
					m.TransmitBytes,
					m.Device,
					host.Host,
					"remote",
				)
			}

			continue
		}

		//
		// ======================
		// WINDOWS REMOTE (EXISTING)
		// ======================
		//

		cmd := `powershell "Get-NetAdapterStatistics | Select ReceivedBytes,SentBytes,Name"`

		output, err := ExecuteCommand(
			host.Host,
			host.Username,
			host.Password,
			cmd,
		)

		if err != nil {
			log.Println("Network Collection Error:", host.Host, err)
			continue
		}

		metrics := parseNetworkStats(output)

		for _, m := range metrics {

			ch <- prometheus.MustNewConstMetric(
				n.rxDesc,
				prometheus.CounterValue,
				m.ReceiveBytes,
				m.Device,
				host.Host,
				"remote",
			)

			ch <- prometheus.MustNewConstMetric(
				n.txDesc,
				prometheus.CounterValue,
				m.TransmitBytes,
				m.Device,
				host.Host,
				"remote",
			)
		}
	}
}

//
// ======================
// WINDOWS PARSER (existing)
// ======================
//
type NetworkMetric struct {
	Device        string
	ReceiveBytes  float64
	TransmitBytes float64
}

func parseNetworkStats(output string) []NetworkMetric {

	var metrics []NetworkMetric

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "Name") ||
			strings.HasPrefix(line, "----") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 3 {
			continue
		}

		rx, err1 := strconv.ParseFloat(fields[0], 64)
		tx, err2 := strconv.ParseFloat(fields[1], 64)

		if err1 != nil || err2 != nil {
			continue
		}

		device := strings.Join(fields[2:], " ")

		metrics = append(metrics, NetworkMetric{
			Device:        device,
			ReceiveBytes:  rx,
			TransmitBytes: tx,
		})
	}

	return metrics
}

//
// ======================
// LINUX PARSER (NEW)
// ======================
//
func parseLinuxNetwork(output string) []NetworkMetric {

	var metrics []NetworkMetric

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if line == "" || strings.Contains(line, "Inter-|") || strings.Contains(line, "face") {
			continue
		}

		parts := strings.Split(line, ":")

		if len(parts) != 2 {
			continue
		}

		device := strings.TrimSpace(parts[0])
		fields := strings.Fields(strings.TrimSpace(parts[1]))

		if len(fields) < 16 {
			continue
		}

		rx, _ := strconv.ParseFloat(fields[0], 64)
		tx, _ := strconv.ParseFloat(fields[8], 64)

		metrics = append(metrics, NetworkMetric{
			Device:        device,
			ReceiveBytes:  rx,
			TransmitBytes: tx,
		})
	}

	return metrics
}

//
// ======================
// MAIN COLLECT
// ======================
//
func (n *NetworkCollector) Collect(ch chan<- prometheus.Metric) {
	n.collectLocal(ch)
	n.collectRemote(ch)
}