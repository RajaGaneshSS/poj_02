package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Host struct {
	Hostname   string  `json:"hostname"`
	Ports      []int   `json:"ports"`
	TLSVersion *string `json:"tls_version"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("error: please provide a JSON file")
		return
	}

	filename := os.Args[1]

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("error reading file: %v\n", err)
		return
	}

	var hosts []Host

	err = json.Unmarshal(data, &hosts)
	if err != nil {
		fmt.Printf("error parsing JSON: %v\n", err)
		return
	}

	fmt.Printf("Loaded %d hosts\n", len(hosts))
}
