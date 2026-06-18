package chat

import "github.com/coder/websocket"

type Client struct {
	Conn     *websocket.Conn
	Username string
	Send     chan []byte
}

func NewClient(conn *websocket.Conn, username string) *Client {
	return &Client{
		Conn:     conn,
		Username: username,
		Send:     make(chan []byte, 256),
	}
}
