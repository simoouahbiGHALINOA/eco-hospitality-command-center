package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-hospitality-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.DefaultOperations().Dashboard(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}
