package ui

// View identifies the active UI page.
type View string

const (
	ViewContainers View = "containers"
	ViewImages     View = "images"
	ViewLogs       View = "logs"
	ViewNetworks   View = "networks"
)

// Router stores which view is currently active.
type Router struct {
	current View
}

func NewRouter() *Router {
	return &Router{current: ViewContainers}
}

func (r *Router) Current() View {
	return r.current
}

func (r *Router) Navigate(view View) {
	r.current = view
}
