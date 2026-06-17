package collectors

import (
	"log"
	"strings"
)

func DetectOS(host RemoteHost) string {

	// Try Linux first
	output, err := ExecuteCommand(
		host.Host,
		host.Username,
		host.Password,
		"uname -s",
	)

	if err == nil {
		if strings.Contains(strings.ToLower(output), "linux") {
			log.Printf("Host %s detected as Linux", host.Host)
			return "linux"
		}
	}

	// Try Windows
	output, err = ExecuteCommand(
	host.Host,
	host.Username,
	host.Password,
	"ver",
)

if err == nil {
	if strings.Contains(strings.ToLower(output), "windows") {
		log.Printf("Host %s detected as Windows", host.Host)
		return "windows"
	}
}

	log.Printf("Host %s OS detection failed", host.Host)

	return "unknown"
}