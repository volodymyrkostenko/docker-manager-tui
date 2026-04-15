package events

import "context"

// StartDockerEvents is a placeholder for Docker event stream integration.
func StartDockerEvents(ctx context.Context) <-chan string {
	_ = ctx
	ch := make(chan string)
	close(ch)
	return ch
}
