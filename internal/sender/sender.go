package sender

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"netops-agent/internal/collector"
	"strings"
	"time"

	"github.com/coder/websocket"
)

func New(apiURL string, deviceID string, authToken string, identity collector.Identity) *Sender {
	wsURL := strings.Replace(apiURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL = strings.TrimRight(wsURL, "/") + "/ws/agent"
	return &Sender{
		wsURL:     wsURL,
		authToken: authToken,
		deviceID:  deviceID,
		identity:  identity,
	}
}

func (s *Sender) connect(ctx context.Context) error {
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	opts := websocket.DialOptions{
		HTTPHeader: http.Header{
			"X-User-Agent":           []string{"netops-agent"},
			"X-Device-ID":            []string{s.deviceID},
			"X-Netops-Authorization": []string{s.authToken},
		},
	}

	conn, resp, err := websocket.Dial(dialCtx, s.wsURL, &opts)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("authentification refusée (401) pour le device %s", s.deviceID)
		}

		return fmt.Errorf("échec de connexion au websocket (%s): %v", s.wsURL, err)
	}

	regMsg := wsMessage{
		Type: "register",
		Payload: registerPayload{
			DeviceID: s.deviceID,
			Identity: s.identity,
		},
	}

	if err := s.writeJSON(ctx, conn, regMsg); err != nil {
		_ = conn.CloseNow()
		return fmt.Errorf("échec de l'envoie du payload register: %v", err)
	}

	s.conn = conn
	go s.readLoop(conn)
	return nil
}

func (s *Sender) writeJSON(ctx context.Context, conn *websocket.Conn, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}

	writeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return conn.Write(writeCtx, websocket.MessageText, data)
}

func (s *Sender) readLoop(conn *websocket.Conn) {
	defer conn.CloseNow()
	for {
		if _, _, err := conn.Read(context.Background()); err != nil {
			s.mu.Lock()
			if s.conn == conn {
				s.conn = nil
			}
			s.mu.Unlock()
			return
		}
	}
}

func (s *Sender) SendHeartbeat(payload *collector.Payload) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil {
		if err := s.connect(context.Background()); err != nil {
			return err
		}
	}

	msg := wsMessage{
		Type:    "heartbeat",
		Payload: payload,
	}

	if err := s.writeJSON(context.Background(), s.conn, msg); err != nil {
		_ = s.conn.CloseNow()
		s.conn = nil
		return fmt.Errorf("échec de l'envoie du heartbeat: %v", err)
	}

	return nil
}

func (s *Sender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn != nil {
		err := s.conn.Close(websocket.StatusNormalClosure, "arrêt de l'agent")
		s.conn = nil
		return err
	}

	return nil
}
