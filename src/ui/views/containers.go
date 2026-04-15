package views

import (
	"context"
	"fmt"

	"github.com/rivo/tview"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/docker"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/state"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/ui/components"
)

// ContainerService defines data operations needed by containers view.
type ContainerService interface {
	ListContainers(ctx context.Context) ([]docker.ContainerInfo, error)
}

// ContainersView is the containers page.
type ContainersView struct {
	table *components.EntityTable
}

func NewContainersView() *ContainersView {
	return &ContainersView{table: components.NewEntityTable()}
}

func (v *ContainersView) Table() *tview.Table {
	return v.table.Primitive()
}

func (v *ContainersView) Primitive() tview.Primitive {
	return v.table.Primitive()
}

func (v *ContainersView) Refresh(ctx context.Context, svc ContainerService, appState *state.AppState) error {
	containers, err := svc.ListContainers(ctx)
	if err != nil {
		appState.LastError = err.Error()
		appState.Status = "Failed to load containers"
		return err
	}

	appState.Containers = containers
	appState.LastError = ""
	appState.Status = fmt.Sprintf("Loaded %d containers", len(containers))
	v.table.RenderContainers(containers)

	return nil
}
