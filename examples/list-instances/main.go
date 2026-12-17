package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	linode "github.com/sharanyasharma8/Linode-Inventory-SDK"
)

func main() {
	token := os.Getenv("LINODE_TOKEN")
	if token == "" {
		log.Fatal("set LINODE_TOKEN before running this example")
	}

	client, err := linode.NewClient(token)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	instances, err := client.ListAllInstances(ctx, linode.ListOptions{})
	if err != nil {
		log.Fatal(err)
	}
	for _, instance := range instances {
		fmt.Printf("%d %s %s %s\n", instance.ID, instance.Label, instance.Region, instance.Status)
	}
}
