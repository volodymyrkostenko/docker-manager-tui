package docker

import (
	"context"

	"github.com/docker/docker/api/types/container"
)

func (c *Client) ListContainers(ctx context.Context) ([]ContainerInfo, error) {
	containers, err := c.sdk.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, err
	}

	result := make([]ContainerInfo, 0, len(containers))
	for _, ctr := range containers {
		name := "N/A"
		if len(ctr.Names) > 0 {
			name = ctr.Names[0]
		}

		result = append(result, ContainerInfo{
			ID:     ctr.ID,
			Name:   name,
			Image:  ctr.Image,
			Status: ctr.Status,
			State:  ctr.State,
		})
	}

	return result, nil
}
