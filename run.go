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

	cluster, err := selectCluster(ctx, client)
	if err != nil {
		return err
	}
	fmt.Printf("You chose cluster: %q\n", cluster)

	service, err := selectService(ctx, client, cluster)
	if err != nil {
		return err
	}
	fmt.Printf("You chose service: %q\n", service)

	task, err := selectTask(ctx, client, cluster, service)
	if err != nil {
		return err
	}
	fmt.Printf("You chose task: %q\n", task)

	container, err := selectContainer(ctx, client, cluster, task)
	if err != nil {
		return err
	}
	fmt.Printf("You chose container: %q\n", container)

	command, err := promptInput("Enter command to execute in container", "/bin/sh")
	if err != nil {
		return err
	}

	err = client.ExecuteCommand(ctx, cluster, task, container, command)
	if err != nil {
		return err
	}

	return nil
}

func selectCluster(ctx context.Context, client *ECSClient) (string, error) {
	clusters, err := client.ListClusters(ctx)
	if err != nil {
		return "", err
	}
	if len(clusters) == 0 {
		return "", fmt.Errorf("no clusters found")
	}

	cluster, err := promptSelect("Select Cluster", clusters)
	if err != nil {
		return "", err
	}
	return cluster, nil
}

func selectService(ctx context.Context, client *ECSClient, cluster string) (string, error) {
	services, err := client.ListServices(ctx, cluster)
	if err != nil {
		return "", err
	}
	if len(services) == 0 {
		return "", fmt.Errorf("no services found in cluster %s", cluster)
	}

	service, err := promptSelect("Select Service", services)
	if err != nil {
		return "", err
	}
	return service, nil
}

func selectTask(ctx context.Context, client *ECSClient, cluster, service string) (string, error) {
	tasks, err := client.ListTasks(ctx, cluster, service)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return "", fmt.Errorf("no tasks found for service %s in cluster %s", service, cluster)
	}

	task, err := promptSelect("Select Task", tasks)
	if err != nil {
		return "", err
	}
	return task, nil
}

func selectContainer(ctx context.Context, client *ECSClient, cluster, task string) (string, error) {
	containers, err := client.ListContainers(ctx, cluster, task)
	if err != nil {
		return "", err
	}
	if len(containers) == 0 {
		return "", fmt.Errorf("no containers found for task %s in cluster %s", task, cluster)
	}

	container, err := promptSelect("Select Container", containers)
	if err != nil {
		return "", err
	}
	return container, nil
}
