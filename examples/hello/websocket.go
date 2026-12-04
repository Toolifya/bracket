package main

import (
	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/websocket"
)

// WebSocket echoes text and binary messages until the client closes the
// connection.
func WebSocket(c *http.Context) error {
	conn, err := websocket.DefaultUpgrader.Upgrade(c.Writer, c.Request)
	if err != nil {
		return err
	}
	defer conn.Close()
	for {
		kind, payload, err := conn.ReadMessage()
		if err != nil {
			return nil
		}
		if err := conn.WriteMessage(kind, payload); err != nil {
			return nil
		}
	}
}
