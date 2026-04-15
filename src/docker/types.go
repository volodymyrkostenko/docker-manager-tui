package docker

// ContainerInfo is a UI-friendly projection of Docker container data.
type ContainerInfo struct {
	ID     string
	Name   string
	Image  string
	Status string
	State  string
}

// ImageInfo represents an image row for future views.
type ImageInfo struct {
	ID       string
	RepoTags []string
	Size     int64
}

// NetworkInfo represents a Docker network.
type NetworkInfo struct {
	ID     string
	Name   string
	Driver string
	Scope  string
}

// VolumeInfo represents a Docker volume.
type VolumeInfo struct {
	Name       string
	Driver     string
	Mountpoint string
}
