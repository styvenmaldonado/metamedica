package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	userID := "user-verification-001"
	wsURL := fmt.Sprintf("ws://localhost:8081?userId=%s", userID)
	apiURL := "http://localhost:3000/v1/notifications"

	// 1. Connect to WebSocket
	log.Printf("Connecting to %s...", wsURL)
	c, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("WebSocket connection failed: %v", err)
	}
	defer c.Close()
	log.Println("WebSocket Connected!")

	// 2. Start Listener in background
	done := make(chan bool)
	go func() {
		log.Println("Waiting for message...")
		_, message, err := c.ReadMessage()
		if err != nil {
			log.Printf("Read error: %v", err)
			return
		}
		log.Printf("RECEIVED MESSAGE: %s", message)
		done <- true
	}()

	// 3. Trigger Notification via API
	time.Sleep(1 * time.Second) // Wait for connection to settle
	log.Println("Sending Notification Request...")

	payload := map[string]interface{}{
		"user_id": userID,
		"type":    "VERIFICATION_TEST",
		"content": map[string]string{
			"title": "Verificación",
			"body":  "Funciona el EventBridge simulado!",
		},
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(apiURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("API Request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 201 {
		log.Fatalf("API returned unexpected status: %d", resp.StatusCode)
	}
	log.Println("Notification Created (HTTP 201)")

	// 4. Wait for verification
	select {
	case <-done:
		log.Println("SUCCESS: End-to-End flow verified!")
	case <-time.After(5 * time.Second):
		log.Fatal("TIMEOUT: Did not receive WebSocket message in time.")
	}
}
