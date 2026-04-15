package components

import "github.com/rivo/tview"

// StatusBar renders one-line app status at the bottom.
type StatusBar struct {
	view *tview.TextView
}

func NewStatusBar() *StatusBar {
	v := tview.NewTextView().
		SetDynamicColors(true).
		SetText("Ready")
	return &StatusBar{view: v}
}

func (s *StatusBar) SetStatus(status string) {
	s.view.SetText(status)
}

func (s *StatusBar) Primitive() *tview.TextView {
	return s.view
}
