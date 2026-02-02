package node

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"main/server/bot/engine"
)

// RegisterAll — call this in main.go
func RegisterAll() {
	// Triggers
	engine.RegisterAsync("schedule", scheduleTriggerAsync)

	// Data fetch
	engine.RegisterAsync("postgres_query", fakePostgresQueryAsync)

	// Emails
	engine.RegisterAsync("send_email", fakeSendEmailAsync)
	engine.RegisterAsync("send_email_batch", fakeSendEmailAsync)
	engine.RegisterAsync("send_final_report", fakeSendEmailAsync)

	// Slack
	engine.Register("send_slack_message", fakeSendSlackSync)
	engine.Register("send_slack_alert", fakeSendSlackSync)

	// Log
	engine.Register("log_error", fakeLogErrorSync)
}

// Schedule trigger — always proceeds
func scheduleTriggerAsync(ctx context.Context, input any, params map[string]any, cb func(engine.NodeResult)) {
	go func() {
		tzName := "UTC"
		if tz, ok := params["timezone"].(string); ok && tz != "" {
			tzName = tz
		}

		loc, err := time.LoadLocation(tzName)
		if err != nil {
			cb(engine.NodeResult{Error: err, Branch: "error"})
			return
		}

		now := time.Now().In(loc)
		cb(engine.NodeResult{
			Output: map[string]any{
				"triggeredAt": now.Format(time.RFC3339),
				"cron":        params["cron"],
				"timezone":    tzName,
			},
			Branch: "main",
		})
	}()
}

// Fake postgres — returns []map[string]any (correct type)
func fakePostgresQueryAsync(ctx context.Context, input any, params map[string]any, cb func(engine.NodeResult)) {
	go func() {
		time.Sleep(time.Duration(rand.Intn(800)+400) * time.Millisecond)

		n := rand.Intn(121)
		rows := make([]map[string]any, n)
		for i := 0; i < n; i++ {
			rows[i] = map[string]any{
				"id":    fmt.Sprintf("u%d", i+1000),
				"email": fmt.Sprintf("u%d@ex.com", i+1),
				"name":  fmt.Sprintf("User %d", i+1),
			}
		}

		cb(engine.NodeResult{
			Output: map[string]any{
				"rows":  rows, // []map[string]any
				"count": n,
			},
			Branch: "main",
		})
	}()
}

// Fake email (async)
func fakeSendEmailAsync(ctx context.Context, input any, params map[string]any, cb func(engine.NodeResult)) {
	go func() {
		time.Sleep(time.Duration(rand.Intn(3000)+1000) * time.Millisecond)
		cb(engine.NodeResult{
			Output: map[string]any{"status": "sent"},
			Branch: "main",
		})
	}()
}

// Fake Slack
func fakeSendSlackSync(input any, params map[string]any) engine.NodeResult {
	channel := params["channel"].(string)
	text := params["text"].(string)

	// Simple placeholder replace
	text = strings.ReplaceAll(text, "{{ $json.rows.length }}", fmt.Sprintf("%d", rand.Intn(100)))
	text = strings.ReplaceAll(text, "{{ $json.batch_count | default(0) }}", "1")

	fmt.Printf("[FAKE SLACK → %s] %s\n", channel, text)

	return engine.NodeResult{Output: map[string]any{"status": "posted"}, Branch: "main"}
}

// Fake log
func fakeLogErrorSync(input any, params map[string]any) engine.NodeResult {
	msg := params["message"].(string)
	msg = strings.ReplaceAll(msg, "{{ $node.current }}", "current")
	msg = strings.ReplaceAll(msg, "{{ $error.message }}", "error occurred")

	fmt.Printf("[FAKE LOG] %s\n", msg)

	return engine.NodeResult{Output: map[string]any{"logged": true}, Branch: "main"}
}
