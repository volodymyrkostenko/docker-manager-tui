package state

// Action describes a user/system action that can mutate state.
type Action string

const (
	ActionRefresh        Action = "refresh"
	ActionQuit           Action = "quit"
	ActionViewContainers Action = "view_containers"
	ActionViewImages     Action = "view_images"
	ActionViewLogs       Action = "view_logs"
	ActionViewNetworks   Action = "view_networks"
)
