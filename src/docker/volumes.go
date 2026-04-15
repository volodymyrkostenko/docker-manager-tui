package docker

import "context"

func (c *Client) ListVolumes(ctx context.Context) ([]VolumeInfo, error) {
	_ = ctx
	return []VolumeInfo{}, nil
}
