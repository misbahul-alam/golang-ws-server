package chat

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"

	"github.com/coder/websocket"
)

type Message struct {
	Username string `json:"username"`
	Message  string `json:"message"`
}

func HandleWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("Error accepting websocket:", err)
		return
	}

	username := r.URL.Query().Get("username")
	if username == "" {
		username = fmt.Sprintf("Anonymous%d", rand.Intn(1000))
	}

	client := NewClient(conn, username)
	hub.Register(client)

	log.Println("Connected:", username)

	go func() {
		defer conn.Close(websocket.StatusNormalClosure, "Goodbye")
		for msg := range client.Send {
			err := conn.Write(r.Context(), websocket.MessageText, msg)
			if err != nil {
				return
			}
		}
	}()

	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			break
		}
		message := Message{
			Username: username,
			Message:  string(data),
		}
		jsonMessage, err := json.Marshal(message)
		if err != nil {
			log.Println("Error marshaling message:", err)
			continue
		}
		hub.Broadcast(jsonMessage, client)
	}

	hub.Unregister(client)
	conn.Close(websocket.StatusNormalClosure, "Goodbye")
	log.Println("Disconnected:", username)
}
