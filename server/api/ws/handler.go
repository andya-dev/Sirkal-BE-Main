package ws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"main/server/core/services"
	"strings"
	"time"

	"github.com/gofiber/websocket/v2"
)

type Message struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data"`
}

type SendMessagePayload struct {
	ConversationID string `json:"conversation_id"`
	ReceiverID     string `json:"receiver_id"`
	Content        string `json:"content"`
}

type WSMessage struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"`
}

func ChatHandler(hub *Hub, service *services.Service) func(*websocket.Conn) {
	return func(c *websocket.Conn) {

		auth := c.Headers("Authorization")
		if auth == "" {
			_ = c.Close()
			return
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			_ = c.Close()
			return
		}

		user, err := service.Me(parts[1])
		if err != nil {
			fmt.Println("WS auth failed:", err)
			_ = c.Close()
			return
		}

		userID := user.UserID.String()
		c.SetReadLimit(3 * 1024)

		hub.Register(userID, c)
		defer func() {
			hub.Unregister(userID)
			_ = c.Close()
		}()

		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				break
			}

			var wsMsg WSMessage
			if err := json.Unmarshal(msg, &wsMsg); err != nil {
				continue
			}

			// Extra safety: payload size check
			if len(msg) > 8*1024 {
				_ = c.WriteJSON(map[string]interface{}{
					"event": "error",
					"code":  "PAYLOAD_TOO_LARGE",
				})
				continue
			}

			switch wsMsg.Event {
			case "send_message":
				var payload SendMessagePayload
				if err := json.Unmarshal(wsMsg.Data, &payload); err != nil {
					continue
				}

				if len([]rune(payload.Content)) > 4096 {
					_ = c.WriteJSON(map[string]interface{}{
						"event": "error",
						"code":  "MESSAGE_TOO_LONG",
						"max":   4096,
					})
					continue
				}

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()

				err := service.ProcessMessageAsync(
					ctx,
					userID,
					payload.ConversationID,
					payload.ReceiverID,
					payload.Content,
				)

				if err != nil {
					if errors.Is(err, services.ErrRateLimited) {
						_ = c.WriteJSON(map[string]interface{}{
							"event":          "error",
							"code":           "RATE_LIMITED",
							"retry_after_ms": 500,
						})
						continue
					}

					_ = c.WriteJSON(map[string]interface{}{
						"event": "error",
						"code":  "INTERNAL_ERROR",
					})
					log.Println("SendMessage error:", err)
				}
			}
		}
	}
}
