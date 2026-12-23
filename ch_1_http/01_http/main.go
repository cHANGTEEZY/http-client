package main

import (
	"fmt"
	"log"
	"strings"
)

func main() {
	issues, err := getIssueData()
	if err != nil {
		log.Fatalf("error getting issue data: %v", err)
	}

	var output strings.Builder

	output.Write(issues)

	fmt.Println(output.String())

}
