package components

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/volodymyrkostenko/docker-manager-tui.git/src/docker"
)

// EntityTable renders tabular entity lists.
type EntityTable struct {
	table *tview.Table
}

func NewEntityTable() *EntityTable {
	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, true).
		SetFixed(1, 0)

	return &EntityTable{table: table}
}

func (e *EntityTable) Primitive() *tview.Table {
	return e.table
}

func (e *EntityTable) RenderContainers(containers []docker.ContainerInfo) {
	e.table.Clear()

	headers := []string{"ID", "NAME", "IMAGE", "STATUS", "STATE"}
	for col, header := range headers {
		e.table.SetCell(0, col,
			tview.NewTableCell(header).
				SetTextColor(tcell.ColorYellow).
				SetAttributes(tcell.AttrBold).
				SetSelectable(false))
	}

	for row, c := range containers {
		color := tcell.ColorWhite
		if c.State == "running" {
			color = tcell.ColorGreen
		} else if c.State == "exited" {
			color = tcell.ColorRed
		}

		id := c.ID
		if len(id) > 12 {
			id = id[:12]
		}

		e.table.SetCell(row+1, 0, tview.NewTableCell(id).SetTextColor(color))
		e.table.SetCell(row+1, 1, tview.NewTableCell(c.Name).SetTextColor(color))
		e.table.SetCell(row+1, 2, tview.NewTableCell(c.Image).SetTextColor(color))
		e.table.SetCell(row+1, 3, tview.NewTableCell(c.Status).SetTextColor(color))
		e.table.SetCell(row+1, 4, tview.NewTableCell(c.State).SetTextColor(color))
	}
}
