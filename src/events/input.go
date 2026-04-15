package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// BindGlobalKeys registers keyboard controls shared across screens.
func BindGlobalKeys(table *tview.Table, app *tview.Application, onRefresh func()) {
	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'r' || event.Rune() == 'R' {
			onRefresh()
			return nil
		}

		if event.Key() == tcell.KeyEscape || event.Rune() == 'q' {
			app.Stop()
			return nil
		}

		return event
	})
}
