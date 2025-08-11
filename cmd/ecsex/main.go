package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Uro3/ecsex"
)

func main() {
	ctx := context.Background()
	client, err := ecsex.NewECSClient(ctx)
	if err != nil {
		fmt.Println("Error creating ECS client:", err)
		os.Exit(1)
	}

	clusters, err := client.ListClusters(ctx)
	if err != nil {
		fmt.Println("Error listing clusters:", err)
		os.Exit(1)
	}

	fmt.Println("ECS Clusters:")
	for _, cluster := range clusters {
		fmt.Println(" -", cluster)
	}

	os.Exit(0)
}
