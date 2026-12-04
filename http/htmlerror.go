package http

import (
	"errors"
	"fmt"
	"html"
	stdhttp "net/http"
	"sort"
	"strings"
)

// HTMLErrorHandler writes a small, escaped HTML error page. It is an opt-in
// ErrorHandler for server-rendered applications that want a readable default
// until they wire a template-aware error renderer.
func HTMLErrorHandler(c *Context, err error) {
	if c == nil || c.Writer == nil || c.Writer.Wrote() {
		return
	}
	e := AsError(err)
	if e == nil {
		e = Internal("")
	}
	title := stdhttp.StatusText(e.Status)
	if title == "" {
		title = "Error"
	}
	message := e.Message
	if e.Status >= 500 {
		message = stdhttp.StatusText(stdhttp.StatusInternalServerError)
	}

	var body strings.Builder
	body.WriteString("<!doctype html>\n<html lang=\"en\">\n<head><meta charset=\"utf-8\"><title>")
	body.WriteString(html.EscapeString(title))
	body.WriteString("</title></head>\n<body>\n<h1>")
	body.WriteString(html.EscapeString(title))
	body.WriteString("</h1>\n")
	if message != "" && message != title {
		body.WriteString("<p>")
		body.WriteString(html.EscapeString(message))
		body.WriteString("</p>\n")
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		fields := validation.Violations()
		keys := make([]string, 0, len(fields))
		for key := range fields {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		if len(keys) > 0 {
			body.WriteString("<ul>\n")
			for _, key := range keys {
				fmt.Fprintf(&body, "<li><strong>%s</strong>: %s</li>\n",
					html.EscapeString(key), html.EscapeString(fields[key]))
			}
			body.WriteString("</ul>\n")
		}
	}
	body.WriteString("</body>\n</html>\n")
	_ = c.Bytes(e.Status, "text/html; charset=utf-8", []byte(body.String()))
}
