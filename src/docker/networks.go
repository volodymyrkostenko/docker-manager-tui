package docker

import "context"

func (c *Client) ListNetworks(ctx context.Context) ([]NetworkInfo, error) {
	_ = ctx
	return []NetworkInfo{}, nil
}
