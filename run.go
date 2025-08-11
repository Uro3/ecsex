package ecsex

import (
	"context"
	"fmt"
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
	if len(clusters) == 0 {
		fmt.Println("No clusters found.")
		return nil
	}

	cluster, err := promptSelect("Select Cluster", clusters)
	if err != nil {
		return err
	}
	fmt.Printf("You chose cluster: %q\n", cluster)

	services, err := client.ListServices(ctx, cluster)
	if err != nil {
		return err
	}
	if len(services) == 0 {
		fmt.Println("No services found in the selected cluster.")
		return nil
	}

	service, err := promptSelect("Select Service", services)
	if err != nil {
		return err
	}
	fmt.Printf("You chose service: %q\n", service)

	tasks, err := client.ListTasks(ctx, cluster, service)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found for the selected service.")
		return nil
	}

	task, err := promptSelect("Select Task", tasks)
	if err != nil {
		return err
	}
	fmt.Printf("You chose task: %q\n", task)

	containers, err := client.ListContainers(ctx, cluster, task)
	if err != nil {
		return err
	}
	if len(containers) == 0 {
		fmt.Println("No containers found for the selected task.")
		return nil
	}

	container, err := promptSelect("Select Container", containers)
	if err != nil {
		return err
	}
	fmt.Printf("You chose container: %q\n", container)

	return nil
}
