package ecsex

import (
	"context"
	"fmt"

	"github.com/manifoldco/promptui"
)

func Run(ctx context.Context) error {
	client, err := NewECSClient(ctx)
	if err != nil {
		return err
	}

	clusters, err := client.ListClusters(ctx)
	if err != nil {
		return err
	}

	prompt := promptui.Select{
		Label: "Select Cluster",
		Items: clusters,
	}
	_, result, err := prompt.Run()
	if err != nil {
		return err
	}
	fmt.Printf("You chose cluster: %q\n", result)

	return nil
}
