package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var senderConn *websocket.Conn
var receiverConn *websocket.Conn

func senderHandler(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	senderConn = conn
	log.Println("Sender connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("Sender disconnected")
			senderConn = nil
			return
		}

		// Send ONLY to receiver
		if receiverConn != nil {
			receiverConn.WriteMessage(websocket.TextMessage, msg)
		}
	}
}

func receiverHandler(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	receiverConn = conn
	log.Println("Receiver connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("Receiver disconnected")
			receiverConn = nil
			return
		}

		// Send ONLY to sender
		if senderConn != nil {
			senderConn.WriteMessage(websocket.TextMessage, msg)
		}
	}
}

func main() {
	// --- SERVER 1: SENDER (8080) ---
	senderMux := http.NewServeMux()
	senderMux.HandleFunc("/ws", senderHandler)

	go func() {
		log.Println("Sender server running on :8080")
		http.ListenAndServe(":8080", senderMux)
	}()

	// --- SERVER 2: RECEIVER (8081) ---
	receiverMux := http.NewServeMux()
	receiverMux.HandleFunc("/ws", receiverHandler)

	log.Println("Receiver server running on :8081")
	http.ListenAndServe(":8081", receiverMux)
}
