package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"main/server/core/model"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
)

var ErrRateLimited = errors.New("rate limited")

func (s *Service) ProcessMessageAsync(
	ctx context.Context,
	senderID string,
	conversationID string,
	receiverID string,
	content string,
) error {

	allowed, err := s.repository.Allow(ctx, senderID)
	if err != nil {
		return err
	}
	if !allowed {
		return ErrRateLimited
	}

	event := model.ChatEvent{
		Event: "send_message",
		Data: model.ChatPayload{
			ConversationID: conversationID,
			SenderID:       senderID,
			ReceiverID:     receiverID,
			Content:        content,
			CreatedAt:      time.Now().UTC(),
		},
	}

	value, err := json.Marshal(event)
	if err != nil {
		return err
	}

	key := []byte(conversationID)
	return s.kafka.Publish(ctx, key, value)
}

func (s *Service) HandleKafkaMessage(data []byte) error {
	var event model.ChatEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return err
	}

	ctx := context.Background()

	switch event.Event {
	case "send_message":
		if err := s.HandleSendMessage(
			ctx,
			event.Data.SenderID,
			event.Data.ReceiverID,
			data,
		); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown event type: %s", event.Event)
	}

	return nil
}

func (s *Service) HandleSendMessage(
	ctx context.Context,
	senderID, receiverID string,
	message []byte,
) error {

	userInput := strings.TrimSpace(string(message))

	// 🔒 0️⃣ WORKFLOW LOCK CHECK
	if sess := s.GetSessionMemory(senderID); sess != nil {
		// EVERYTHING goes here until workflow ends
		return s.HandleWorkflowStep(
			ctx,
			senderID,
			receiverID,
			userInput,
			sess,
		)
	}

	// 🧠 IDLE MODE BELOW

	userScope, err := s.LoadUserContext(ctx, senderID)
	if err != nil {
		s.sendError(receiverID)
		return err
	}

	workflowRes, err := s.GetUserWorkflows()
	if err != nil {
		s.sendError(receiverID)
		return err
	}

	// 1️⃣ Numeric workflow selection
	if wf, ok := detectWorkflowByNumber(userInput, workflowRes.Workflows); ok {
		return s.AskWorkflowConfirmation(senderID, receiverID, *wf)
	}

	// 2️⃣ Text workflow selection
	if wf, ok := detectWorkflowByText(userInput, workflowRes.Workflows); ok {
		return s.AskWorkflowConfirmation(senderID, receiverID, *wf)
	}

	// 3️⃣ AI ROUTER (ONLY WHEN IDLE)
	systemRule := s.GetRouterPrompt()

	messages := []llms.MessageContent{
		systemMessage(systemRule),
		humanMessageWithScope(
			userInput,
			workflowRes.AsString,
			userScope,
		),
	}

	resp, err := s.ai.GenerateContent(
		ctx,
		messages,
		llms.WithTemperature(0),
	)
	if err != nil {
		return err
	}

	if len(resp.Choices) == 0 {
		return errors.New("empty AI response")
	}

	var routerResp model.RouterResponse
	if err := json.Unmarshal(
		[]byte(resp.Choices[0].Content),
		&routerResp,
	); err != nil {
		return err
	}

	fmt.Println("aaaa", routerResp)

	// 4️⃣ ACTIVITY HANDLING (IDLE ONLY)
	if routerResp.Activity.Type != "none" &&
		routerResp.Activity.Confidence >= 0.6 &&
		routerResp.Type == "casual_chat" {

		handled, err := s.handleActivityIntent(
			ctx,
			senderID,
			receiverID,
			routerResp.Activity,
		)

		if err != nil || handled {
			return err
		}
	}

	// 5️⃣ WORKFLOW INTENT
	switch routerResp.Type {

	case "direct_workflow", "suggest_workflow":

		if len(routerResp.Workflows) == 0 {
			s.rt.SendTo(receiverID, []byte(
				"I couldn’t determine a valid workflow. Please choose from the list.",
			))
			return nil
		}

		wfID := routerResp.Workflows[0].ID
		conf := routerResp.Workflows[0].Confidence

		if conf < 0.6 {
			s.rt.SendTo(receiverID, []byte(
				"I’m not sure which workflow you want. Please reply with the number.",
			))
			return nil
		}

		wf, ok := findWorkflowByID(wfID, workflowRes.Workflows)
		if !ok {
			s.rt.SendTo(receiverID, []byte(
				"Sorry, that workflow is no longer available.",
			))
			return nil
		}

		return s.AskWorkflowConfirmation(senderID, receiverID, wf)

	case "casual_chat":
		s.rt.SendTo(receiverID, []byte(
			"Got it 👍 Let me know if you want to start a workflow.",
		))
		return nil

	default:
		return fmt.Errorf("unknown router type: %s", routerResp.Type)
	}
}

func (s *Service) GetUserWorkflows() (model.GetUserWorkflowsResponse, error) {
	workflows := []model.Workflow{
		{
			ID:          1,
			Code:        "pay_bpjs",
			Description: "Pay BPJS bill",
			Mode:        "interactive",
			Questions: []model.WorkflowQuestion{
				{ID: "account", Question: "What is your BPJS account number?", Required: true},
				{ID: "amount", Question: "How much do you want to pay?", Required: true},
			},
		},
		{
			ID:          2,
			Code:        "reserve_restaurant",
			Description: "Reserve a restaurant table",
			Mode:        "interactive",
			Questions: []model.WorkflowQuestion{
				{ID: "restaurant", Question: "Which restaurant?", Required: true},
				{ID: "time", Question: "Reservation time?", Required: true},
			},
		},
	}

	var sb strings.Builder
	for i, wf := range workflows {
		sb.WriteString(fmt.Sprintf(
			"%d. %s → %s",
			i+1,
			wf.Code,
			wf.Description,
		))

		if i < len(workflows)-1 {
			sb.WriteString(" ")
		}
	}

	resp := model.GetUserWorkflowsResponse{
		Workflows: workflows,
		AsString:  sb.String(),
	}

	return resp, nil
}

func (s *Service) GetRouterPrompt() string {
	return `
You are an Intent Classification Engine for a workflow-based chatbot.

Your tasks:
1. Detect workflow intent:
   - "direct_workflow"
   - "suggest_workflow"
   - "casual_chat"

2. Detect activity intent:
   - "log_activity" → user says they did an activity
   - "complete_activity" → user says they already finished it
   - "check_activity" → user asks if they did it
   - "none"

3. Identify activity target and time reference if present.

You must respond ONLY in valid JSON.

JSON format:
{
  "type": "direct_workflow | casual_chat | suggest_workflow",
  "workflows": [
    { "id": 0, "confidence": 0.0 }
  ],
  "activity": {
    "type": "log_activity | complete_activity | check_activity | none",
    "target": "",
    "time": "today | yesterday | unspecified",
    "confidence": 0.0
  },
  "reason": "short explanation"
}

Rules:
- Do not invent workflows.
- If type is "casual_chat", workflows must be empty.
- Activity may exist alongside workflow intent.
- Never answer the user directly.
`
}
