package main

import (
	"ct-agent/collectors"
	"log"
	"github.com/prometheus/client_golang/prometheus"
)

type Host struct {
	Name string
	Type string
}

func getHostsFromDB() []Host {
	return []Host{
		{Name: "192.168.86.25", Type: "local"},
		{Name: "192.168.86.24", Type: "remote"},
		{Name: "192.168.86.23", Type: "remote"},
		//{Name: "192.168.40.97", Type: "remote"},
		{Name: "192.168.86.35", Type: "remote"},
		{Name: "192.168.86.36", Type: "remote"},
	}
}

func InitCollectors(registry *prometheus.Registry) {

	hosts := getHostsFromDB()

	var localHosts []string
var remoteHosts []collectors.RemoteHost

for _, h := range hosts {

	if h.Type == "local" {
		localHosts = append(localHosts, h.Name)
	} else {

		var rh collectors.RemoteHost

		if h.Name == "192.168.40.97" {
			rh = collectors.RemoteHost{
				Host:     h.Name,
				Username: "exporter",
				Password: "exporter",
			}
		} else {
			rh = collectors.RemoteHost{
				Host:     h.Name,
				Username: "exporter",
				Password: "password123",
			}
		}

		rh.OSType = collectors.DetectOS(rh)

		log.Printf(
			"Host=%s OSType=%s",
			rh.Host,
			rh.OSType,
		)

		remoteHosts = append(remoteHosts, rh)
	}
}
	registry.MustRegister(
		collectors.NewCPUCollector(localHosts, remoteHosts),
	)
	registry.MustRegister(
	 	collectors.NewMemoryCollector(localHosts, remoteHosts),
	 )
	registry.MustRegister(
	 	collectors.NewDiskCollector(
	localHosts,
	remoteHosts,
))
	 	registry.MustRegister(
	collectors.NewNetworkCollector(
		localHosts,
		remoteHosts,
	),
)
}