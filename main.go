package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// --- DATA STRUCTURES ---
type Player struct {
	ID      string `json:"id"`
	ShortID string `json:"shortId"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	Score   int    `json:"score"`
	Status  string `json:"status"`
	Color   string `json:"color"`
}

type GameState struct {
	Players       []Player `json:"players"`
	Winner        string   `json:"winner"`
	WinnerShortID string   `json:"winnerShortId"`
	IsLocked      bool     `json:"isLocked"`
	Type          string   `json:"type"` // NEW: To identify Heartbeats
}

type Message struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
	Target  string `json:"target"`
	Value   int    `json:"value"`
}

// --- GLOBAL STATE ---
var (
	clients            = make(map[*websocket.Conn]*Player)
	broadcast          = make(chan GameState)
	mu                 sync.Mutex
	isLocked           = false
	roundWinner        = ""
	roundWinnerShortID = ""
	upgrader           = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/ws", handleConnections)

	go handleMessages()
	go startHeartbeat() // NEW: Starts the pulse

	fmt.Println("Almjles Game Server Started on :8081")
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	rand.Seed(time.Now().UnixNano())
	shortID := strconv.Itoa(rand.Intn(900) + 100)

	player := &Player{
		ID:      uuid.New().String(),
		ShortID: shortID,
		Role:    "PLAYER",
		Status:  "IDLE",
		Color:   "transparent",
	}

	mu.Lock()
	clients[ws] = player
	mu.Unlock()

	for {
		var msg Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			// If reading fails, remove client immediately
			mu.Lock()
			delete(clients, ws)
			mu.Unlock()
			sendUpdate()
			break
		}
		mu.Lock()
		processMessage(player, msg)
		mu.Unlock()
	}
}

func processMessage(p *Player, msg Message) {
	switch msg.Type {
	case "JOIN":
		p.Name = msg.Payload
		sendUpdate()
	case "ROLE":
		p.Role = msg.Payload
		sendUpdate()
	case "BUZZ":
		if !isLocked && p.Role == "PLAYER" {
			isLocked = true
			roundWinner = p.Name
			roundWinnerShortID = p.ShortID
			p.Status = "BUZZED"
			for _, other := range clients {
				if other.ID != p.ID && other.Role == "PLAYER" {
					other.Status = "LOCKED"
				}
			}
			sendUpdate()
		}
	case "RESET":
		if p.Role == "HOST" {
			isLocked = false
			roundWinner = ""
			roundWinnerShortID = ""
			for _, other := range clients {
				other.Status = "IDLE"
			}
			sendUpdate()
		}
	case "SCORE":
		if p.Role == "HOST" {
			targetColor := "transparent"
			for _, other := range clients {
				if other.ID == msg.Target {
					targetColor = other.Color
					break
				}
			}
			for _, other := range clients {
				if other.ID == msg.Target || (targetColor != "transparent" && other.Color == targetColor) {
					other.Score += msg.Value
				}
			}
			sendUpdate()
		}
	case "COLOR":
		if p.Role == "HOST" {
			for _, other := range clients {
				if other.ID == msg.Target {
					other.Color = msg.Payload
				}
			}
			sendUpdate()
		}
	}
}

// NEW: This routine cleans up dead phones every 5 seconds
func startHeartbeat() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		// Send a silent ping to everyone
		// We reuse the broadcast channel to keep it thread-safe
		broadcast <- GameState{Type: "HEARTBEAT"}
	}
}

func handleMessages() {
	for state := range broadcast {
		// We loop through clients and try to write to them
		for client := range clients {
			err := client.WriteJSON(state)
			if err != nil {
				// WRITE FAILED: This means the phone is closed/gone.
				client.Close()
				mu.Lock()
				delete(clients, client)
				mu.Unlock()
			}
		}

		// If it was a heartbeat that found dead clients, we might want to update the UI
		// But usually the next regular update fixes the list visually.
	}
}

func sendUpdate() {
	var list []Player
	for _, p := range clients {
		if p.Name != "" {
			list = append(list, *p)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })

	broadcast <- GameState{
		Players:       list,
		Winner:        roundWinner,
		WinnerShortID: roundWinnerShortID,
		IsLocked:      isLocked,
		Type:          "UPDATE",
	}
}
