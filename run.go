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
	if len(clusters) == 0 {
		fmt.Println("No clusters found.")
		return nil
	}

	prompt := promptui.Select{
		Label: "Select Cluster",
		Items: clusters,
	}
	_, cluster, err := prompt.Run()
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

	prompt = promptui.Select{
		Label: "Select Service",
		Items: services,
	}
	_, service, err := prompt.Run()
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

	prompt = promptui.Select{
		Label: "Select Task",
		Items: tasks,
	}
	_, task, err := prompt.Run()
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

	prompt = promptui.Select{
		Label: "Select Container",
		Items: containers,
	}
	_, container, err := prompt.Run()
	if err != nil {
		return err
	}
	fmt.Printf("You chose container: %q\n", container)

	return nil
}
