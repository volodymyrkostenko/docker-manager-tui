package components

import "github.com/rivo/tview"

// DetailPanel is a reusable side/info panel.
type DetailPanel struct {
	view *tview.TextView
}

func NewDetailPanel() *DetailPanel {
	v := tview.NewTextView().SetText("Details")
	return &DetailPanel{view: v}
}

func (d *DetailPanel) Primitive() *tview.TextView {
	return d.view
}
