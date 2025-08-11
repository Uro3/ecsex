package ecsex

import (
	"context"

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
