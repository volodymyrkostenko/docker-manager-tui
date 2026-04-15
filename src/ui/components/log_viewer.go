package components

import "github.com/rivo/tview"

// LogViewer displays stream or static logs.
type LogViewer struct {
	view *tview.TextView
}

func NewLogViewer() *LogViewer {
	v := tview.NewTextView().SetDynamicColors(true).SetText("Logs")
	return &LogViewer{view: v}
}

func (l *LogViewer) Primitive() *tview.TextView {
	return l.view
}
