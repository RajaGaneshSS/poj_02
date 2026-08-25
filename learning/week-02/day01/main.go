package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Host struct {
	Hostname string `json:"hostname"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <json-file>")
		return
	}

	data, err := os.ReadFile(os.Args[1])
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

	unique := make(map[string]bool)

	for _, host := range hosts {
		unique[host.Hostname] = true
	}

	var hostnames []string

	for hostname := range unique {
		hostnames = append(hostnames, hostname)
	}

	sort.Strings(hostnames)

	fmt.Println("Unique hostnames:")

	for _, hostname := range hostnames {
		fmt.Println(hostname)
	}
}
