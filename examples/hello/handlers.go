package main

import (
	"sync"

	"github.com/Toolifya/bracket/http"
)

var appViews = sync.OnceValues(NewViews)

// UserController demonstrates a method-based controller.
type UserController struct{}

var users = &UserController{}

// Home renders the embedded home view inside the shared layout.
func Home(c *http.Context) error {
	engine, err := appViews()
	if err != nil {
		return err
	}
	return engine.Render(c, http.StatusOK, "home", map[string]string{
		"Title":     "bracket",
		"Framework": "bracket",
		"Message":   "merhaba, dünya",
		"Footer":    "compile-time Go framework",
	})
}

// Health reports that the process is alive.
func Health(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// Show returns the id captured from /users/{id}.
func (u *UserController) Show(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"id": c.Param("id")})
}

// Create accepts a validated JSON body and echoes it back.
func (u *UserController) Create(c *http.Context) error {
	var input CreateUser
	if err := c.BindJSON(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]string{
		"id":    "1",
		"name":  input.Name,
		"email": input.Email,
	})
}

// CreateForm accepts a URL-encoded form body and echoes it back.
func (u *UserController) CreateForm(c *http.Context) error {
	var input CreateUser
	if err := c.BindForm(&input); err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, map[string]string{
		"id":    "1",
		"name":  input.Name,
		"email": input.Email,
	})
}

// Files demonstrates a catch-all parameter.
func Files(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"path": c.Param("path")})
}

// EventCount reports how many generated listeners have run.
func EventCount(c *http.Context) error {
	return c.JSON(http.StatusOK, map[string]int64{"registrations": registrationCount.Load()})
}

// Progress streams a short Server-Sent Events sequence.
func Progress(c *http.Context) error {
	stream, err := c.EventStream()
	if err != nil {
		return err
	}
	for _, percent := range []int{25, 50, 100} {
		if err := stream.Send("progress", map[string]int{"percent": percent}); err != nil {
			return nil // client disconnected
		}
	}
	return stream.Comment("done")
}
