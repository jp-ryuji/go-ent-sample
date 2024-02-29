package main

import (
	"context"
	"entdemo/infra"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	infra.Initialize()
	client := infra.SetupDB()
	defer client.Close()

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}
}
