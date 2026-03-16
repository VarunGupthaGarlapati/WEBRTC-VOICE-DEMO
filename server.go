package main

import (
	"log"
	"net/http"
	"os/exec"

	"github.com/gorilla/websocket"
)

var clients = make(map[*websocket.Conn]bool)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func handleWS(w http.ResponseWriter, r *http.Request) {

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	clients[conn] = true
	log.Println("Client connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			delete(clients, conn)
			conn.Close()
			log.Println("Client disconnected")
			break
		}

		// send message to all OTHER clients
		for client := range clients {

			if client != conn {
				client.WriteMessage(websocket.TextMessage, msg)
			}

		}
	}
}

func speakHandler(w http.ResponseWriter, r *http.Request) {

	text := r.URL.Query().Get("text")

	cmd := exec.Command("espeak-ng", "-w", "voice.wav", text)

	err := cmd.Run()
	if err != nil {
		http.Error(w, "TTS failed", 500)
		return
	}

	http.ServeFile(w, r, "voice.wav")
}

func main() {

	http.Handle("/", http.FileServer(http.Dir("./public")))
	http.HandleFunc("/ws", handleWS)
	http.HandleFunc("/speak", speakHandler)

	log.Println("Server running on :8080")

	http.ListenAndServe(":8080", nil)
}