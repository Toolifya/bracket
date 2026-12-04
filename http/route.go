package http

// Route is a single registered route.
type Route struct {
	Method  string
	Pattern string
	Params  []string
	Handler HandlerFunc
}
