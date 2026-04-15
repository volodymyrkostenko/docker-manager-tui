package state

import "github.com/volodymyrkostenko/docker-manager-tui.git/src/docker"

// AppState keeps runtime data shared by UI and event handlers.
type AppState struct {
	ActiveView string
	Containers []docker.ContainerInfo
	Status     string
	LastError  string
}

func NewAppState() *AppState {
	return &AppState{
		ActiveView: "containers",
		Status:     "Ready",
	}
}
