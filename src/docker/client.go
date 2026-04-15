package docker

import "github.com/docker/docker/client"

// Client wraps Docker SDK client and provides app-level methods.
type Client struct {
	sdk *client.Client
}

func NewClient() (*Client, error) {
	sdk, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return &Client{sdk: sdk}, nil
}
