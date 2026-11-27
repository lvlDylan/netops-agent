package sender

import (
	"netops-agent/internal/collector"
	"sync"

	"github.com/coder/websocket"
)

type wsMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type registerPayload struct {
	DeviceID string             `json:"device_id"`
	Identity collector.Identity `json:"identity"`
}

type Sender struct {
	wsURL     string
	deviceID  string
	authToken string
	identity  collector.Identity

	mu   sync.Mutex
	conn *websocket.Conn
}
