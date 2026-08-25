package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Host struct {
	Hostname   string  `json:"hostname"`
	Port       int     `json:"port"`
	TLSVersion *string `json:"tls_version"`
}

func main() {
	data, err := os.ReadFile("hosts.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	var hosts []Host

	err = json.Unmarshal(data, &hosts)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	missingTLS := 0

	for _, host := range hosts {
		if host.TLSVersion == nil || *host.TLSVersion == "" {
			missingTLS++
		}
	}

	fmt.Println("Total hosts:", len(hosts))
	fmt.Println("Hosts with missing TLS:", missingTLS)
}
