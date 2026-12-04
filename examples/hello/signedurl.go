package main

import (
	"time"

	"github.com/Toolifya/bracket/auth"
	"github.com/Toolifya/bracket/http"
)

// demoSignedURLSecret is a fixed example key. Production code should load the
// secret from configuration instead of keeping it in source.
var demoSignedURLSecret = []byte("bracket-example-signed-url-secret")

// Sign returns a time-limited URL for the demo media file. A real application
// should authenticate this endpoint before handing out media URLs.
func Sign(c *http.Context) error {
	signed, err := auth.SignURL(URLs{}.Media("episode-1.mp4"), demoSignedURLSecret, 10*time.Minute)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]string{"url": signed})
}

// Media is reachable only through a valid signed URL.
func Media(c *http.Context) error {
	return c.String(http.StatusOK, "%s", c.Param("path"))
}
