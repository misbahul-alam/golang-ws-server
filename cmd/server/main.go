package main

import (
	"log"
	"net/http"

	"github.com/misbahul-alam/golang-ws-server/internal/chat"
)

func main() {
	hub := chat.NewHub()

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		chat.HandleWebSocket(hub, w, r)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Server started on :8080")
	log.Println("Open http://localhost:8080 in your browser to connect")
	log.Println("Use the 'username' query parameter to set your username, e.g., http://localhost:8080/ws?username=Name")
	log.Println("Press Ctrl+C to stop the server")

	log.Fatal(server.ListenAndServe())
}
