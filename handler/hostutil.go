package handler

import (
	"net"
	"os"
	"strings"
)

func isLocalHost(host string) bool {

	localHost, _ := os.Hostname()

	// localhost or hostname check
	if host == "localhost" ||
		host == "127.0.0.1" ||
		strings.EqualFold(host, localHost) {
		return true
	}

	// local IP check
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}

	for _, addr := range addrs {

		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		if ipNet.IP.String() == host {
			return true
		}
	}

	return false
}