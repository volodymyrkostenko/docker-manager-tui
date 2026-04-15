package main

import (
	"context"
	"log"

	"github.com/rivo/tview"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/docker"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/events"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/state"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/ui"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/ui/components"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/ui/views"
)

func main() {
	ctx := context.Background()
	dockerClient, err := docker.NewClient()
	if err != nil {
		log.Fatalf("Connection Docker: %v", err)
	}

	appState := state.NewAppState()
	router := ui.NewRouter()
	_ = router

	app := tview.NewApplication()
	containersView := views.NewContainersView()
	statusBar := components.NewStatusBar()

	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(containersView.Primitive(), 0, 1, true).
		AddItem(statusBar.Primitive(), 1, 0, false)

	refresh := func() {
		if err := containersView.Refresh(ctx, dockerClient, appState); err != nil {
			statusBar.SetStatus("Error: " + appState.LastError)
			return
		}

		statusBar.SetStatus(appState.Status)
	}

	refresh()
	events.BindGlobalKeys(containersView.Table(), app, refresh)

	if err := app.SetRoot(layout, true).Run(); err != nil {
		log.Fatalf("TUI Error	: %v", err)
	}
}
