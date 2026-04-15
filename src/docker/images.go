package docker

import "context"

func (c *Client) ListImages(ctx context.Context) ([]ImageInfo, error) {
	_ = ctx
	return []ImageInfo{}, nil
}
