package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"collab-engine/internal/protocol"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister <- c
		c.conn.Close()
	}()
	for {
		_, rawMessage, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("error: %v", err)
			break
		}
		var msg protocol.Message
		if err := json.Unmarshal(rawMessage, &msg); err != nil {
			log.Printf("Invalid message format: %v", err)
			continue
		}

		if msg.Event != "" {
			var op protocol.Operation
			if err := json.Unmarshal(msg.Data, &op); err != nil {
				log.Printf("Skip broadcast: Data format error pada event %s: %v", msg.Event, err)
				continue
			}
			c.hub.Broadcast <- rawMessage
		}

	}
}

func (c *Client) WritePump() {
	defer func() {
		c.conn.Close()
	}()
	for {
		message, ok := <-c.send
		if !ok {
			c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}
		c.conn.WriteMessage(websocket.TextMessage, message)
	}
}

func ServeWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	client.hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}
