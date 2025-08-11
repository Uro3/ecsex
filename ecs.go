package ecsex

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
)

type ECSClient struct {
	client *ecs.Client
}

func NewECSClient(ctx context.Context) (*ECSClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	client := ecs.NewFromConfig(cfg)
	return &ECSClient{client: client}, nil
}

func (c *ECSClient) ListClusters(ctx context.Context) ([]string, error) {
	res, err := c.client.ListClusters(ctx, &ecs.ListClustersInput{})
	if err != nil {
		return nil, err
	}

	return res.ClusterArns, nil
}

func (c *ECSClient) ListServices(ctx context.Context, cluster string) ([]string, error) {
	if cluster == "" {
		return nil, fmt.Errorf("cluster ARN cannot be empty")
	}
	res, err := c.client.ListServices(ctx, &ecs.ListServicesInput{
		Cluster: &cluster,
	})
	if err != nil {
		return nil, err
	}

	return res.ServiceArns, nil
}

func (c *ECSClient) ListTasks(ctx context.Context, cluster string, service string) ([]string, error) {
	if cluster == "" || service == "" {
		return nil, fmt.Errorf("cluster and service ARNs cannot be empty")
	}
	res, err := c.client.ListTasks(ctx, &ecs.ListTasksInput{
		Cluster:    &cluster,
		ServiceName: &service,
	})
	if err != nil {
		return nil, err
	}

	return res.TaskArns, nil
}

func (c *ECSClient) ListContainers(ctx context.Context, cluster string, task string) ([]string, error) {
	if cluster == "" || task == "" {
		return nil, fmt.Errorf("cluster and task ARNs cannot be empty")
	}
	res, err := c.client.DescribeTasks(ctx, &ecs.DescribeTasksInput{
		Cluster: &cluster,
		Tasks:   []string{task},
	})
	if err != nil {
		return nil, err
	}

	if len(res.Tasks) == 0 {
		return nil, fmt.Errorf("no tasks found for cluster %s and task %s", cluster, task)
	}

	var containers []string
	for _, container := range res.Tasks[0].Containers {
		containers = append(containers, *container.Name)
	}

	return containers, nil
}

func (c *ECSClient) ExecuteCommand(ctx context.Context, cluster string, task string, container string, command string) error {
	if cluster == "" || task == "" || container == "" {
		return fmt.Errorf("cluster ARN, task ARN, and container name cannot be empty")
	}

	cmd := exec.Command("sh", "-c", fmt.Sprintf("aws ecs execute-command --interactive --cluster %s --task %s --container %s --command \"%s\"", cluster, task, container, command))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
