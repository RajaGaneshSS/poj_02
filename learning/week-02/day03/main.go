package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type Host struct {
	Hostname   string  `json:"hostname"`
	Port       int     `json:"port"`
	TLSVersion *string `json:"tls_version"`
}

func main() {
	// Create flags
	port := flag.Int("port", -1, "filter hosts by port")
	missingTLS := flag.Bool("missing-tls", false, "show hosts with missing TLS")

	// Parse command-line flags
	flag.Parse()

	// Read hosts.json
	data, err := os.ReadFile("hosts.json")
	if err != nil {
		fmt.Println("Error reading hosts.json:", err)
		return
	}

	// Parse JSON
	var hosts []Host

	err = json.Unmarshal(data, &hosts)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	// Filter and print hosts
	for _, host := range hosts {

		// Apply port filter
		if *port != -1 && host.Port != *port {
			continue
		}

		// Apply missing TLS filter
		if *missingTLS {
			if host.TLSVersion != nil && *host.TLSVersion != "" {
				continue
			}
		}

		fmt.Printf("Hostname: %s, Port: %d\n", host.Hostname, host.Port)
	}
}
