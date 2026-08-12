package main

import (
	"encoding/json"
	"flag"
	"fmt"
)

type Greeting struct {
	Message string `json:"message"`
}

func main() {
	name := flag.String("name", "", "name to greet")
	jsonOutput := flag.Bool("json", false, "output greeting as JSON")

	flag.Parse()

	message := fmt.Sprintf("Hello, %s!", *name)

	if *jsonOutput {
		output := Greeting{Message: message}
		data, err := json.Marshal(output)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(string(data))
		return
	}

	fmt.Println(message)
}
