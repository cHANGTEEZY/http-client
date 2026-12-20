package main

import (
	"fmt"
	"log"
)

func main() {
	issues, err := getIssueData()
	if err != nil {
		log.Fatalf("error getting issue data: %v", err)
	}

	output := ""

	for _, data := range issues {
		output += string(data)
	}

	fmt.Println(output)

}
