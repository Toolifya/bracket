package http

import (
	"encoding/json"
	"errors"
	"fmt"
	stdhttp "net/http"
)

// ProblemContentType is the media type for RFC 9457 problem details.
const ProblemContentType = "application/problem+json"

// Problem is an RFC 9457 problem details document. It implements error and can
// be returned directly from handlers. Status values outside 400-599 become 500.
type Problem struct {
	Type       string         `json:"type,omitempty"`
	Title      string         `json:"title,omitempty"`
	Status     int            `json:"status,omitempty"`
	Detail     string         `json:"detail,omitempty"`
	Instance   string         `json:"instance,omitempty"`
	Extensions map[string]any `json:"-"`
	Err        error          `json:"-"`
}

// NewProblem creates a problem detail. Empty titles use the standard status
// text. The type defaults to "about:blank".
func NewProblem(status int, title, detail string) *Problem {
	status = normalizeProblemStatus(status)
	if title == "" {
		title = stdhttp.StatusText(status)
	}
	return &Problem{
		Type:   "about:blank",
		Title:  title,
		Status: status,
		Detail: detail,
	}
}

// Error implements error.
func (p *Problem) Error() string {
	if p == nil {
		return "http: nil problem"
	}
	if p.Detail == "" {
		return fmt.Sprintf("%d %s", p.Status, p.Title)
	}
	return fmt.Sprintf("%d %s: %s", p.Status, p.Title, p.Detail)
}

// Unwrap exposes the wrapped error.
func (p *Problem) Unwrap() error {
	if p == nil {
		return nil
	}
	return p.Err
}

// WithError returns a copy that wraps err for logging without exposing it to
// clients unless the handler is a Problem.
func (p *Problem) WithError(err error) *Problem {
	if p == nil {
		return nil
	}
	clone := *p
	clone.Err = err
	return &clone
}

// WithExtension returns a copy with an RFC 9457 extension member. Reserved
// members are not replaced when the problem is rendered.
func (p *Problem) WithExtension(key string, value any) *Problem {
	if p == nil {
		return nil
	}
	clone := *p
	clone.Extensions = make(map[string]any, len(p.Extensions)+1)
	for name, existing := range p.Extensions {
		clone.Extensions[name] = existing
	}
	clone.Extensions[key] = value
	return &clone
}

// MarshalJSON merges extension members into the top-level object.
func (p Problem) MarshalJSON() ([]byte, error) {
	type alias Problem
	base, err := json.Marshal(alias(p))
	if err != nil || len(p.Extensions) == 0 {
		return base, err
	}
	var object map[string]any
	if err := json.Unmarshal(base, &object); err != nil {
		return nil, err
	}
	for key, value := range p.Extensions {
		if _, reserved := object[key]; !reserved {
			object[key] = value
		}
	}
	return json.Marshal(object)
}

// ProblemHandler writes errors as RFC 9457 problem details. It is an opt-in
// ErrorHandler for applications that prefer application/problem+json over the
// default {"error": ...} envelope.
func ProblemHandler(c *Context, err error) {
	if c == nil || c.Writer == nil || c.Writer.Wrote() {
		return
	}
	problem := problemFromError(err)
	data, marshalErr := json.Marshal(problem)
	if marshalErr != nil {
		problem = NewProblem(stdhttp.StatusInternalServerError, "", "")
		data, _ = json.Marshal(problem)
	}
	_ = c.Bytes(problem.Status, ProblemContentType, data)
}

func problemFromError(err error) *Problem {
	var problem *Problem
	if errors.As(err, &problem) {
		clone := *problem
		clone.Status = normalizeProblemStatus(clone.Status)
		if clone.Type == "" {
			clone.Type = "about:blank"
		}
		if clone.Title == "" {
			clone.Title = stdhttp.StatusText(clone.Status)
		}
		return &clone
	}

	e := AsError(err)
	status := stdhttp.StatusInternalServerError
	if e != nil {
		status = e.Status
	}
	status = normalizeProblemStatus(status)
	title := stdhttp.StatusText(status)
	detail := ""
	if e != nil && e.Message != "" && e.Message != title && status < 500 {
		detail = e.Message
	}
	problem = &Problem{
		Type:   "about:blank",
		Title:  title,
		Status: status,
		Detail: detail,
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		problem.Extensions = map[string]any{"errors": validation.Violations()}
	}
	return problem
}

func normalizeProblemStatus(status int) int {
	if status < 400 || status > 599 {
		return stdhttp.StatusInternalServerError
	}
	return status
}
