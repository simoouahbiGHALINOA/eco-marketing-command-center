package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-marketing-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "campaign-event", Priority: 5},
		{ID: "secondary", Action: "campaign-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Marketing operations: %v\n", result.Accepted)
}
