package services

import (
	"context"
	"encoding/json"
	"fmt"
	"main/server/core/model"
	"strings"
	"time"

	"github.com/tmc/langchaingo/llms"
)

func (s *Service) AskWorkflowConfirmation(
	userID, receiverID string,
	wf model.Workflow,
) error {

	s.SetSessionMemory(userID, &model.WorkflowSession{
		UserID:     userID,
		WorkflowID: wf.ID,
		StepIndex:  -1,
		Confirmed:  false,
		Answers:    map[string]string{},
		LastActive: time.Now(),
	})

	msg := fmt.Sprintf(
		"⚠️ Start workflow?\n\n%s\n%s\n\nReply YES or NO\n(Type CANCEL to abort)",
		wf.Code,
		wf.Description,
	)

	s.rt.SendTo(receiverID, []byte(msg))
	return nil
}

func (s *Service) HandleWorkflowStep(
	ctx context.Context,
	userID, receiverID, input string,
	sess *model.WorkflowSession,
) error {

	// ⏱ Timeout
	if time.Since(sess.LastActive) > 10*time.Minute {
		s.ClearSessionMemory(userID)
		s.rt.SendTo(receiverID, []byte("⌛ Workflow expired. Please start again."))
		return nil
	}
	sess.LastActive = time.Now()

	input = strings.TrimSpace(input)

	// 🛑 Cancel escape hatch
	if strings.EqualFold(input, "cancel") {
		s.ClearSessionMemory(userID)
		s.rt.SendTo(receiverID, []byte("❌ Workflow cancelled."))
		return nil
	}

	wf, err := s.repository.GetWorkflowByID(ctx, sess.WorkflowID)
	if err != nil {
		s.ClearSessionMemory(userID)
		s.rt.SendTo(receiverID, []byte("❌ Workflow not found."))
		return err
	}

	// 1️⃣ Confirmation phase
	if !sess.Confirmed {
		confirm, err := s.ClassifyConfirmation(ctx, input)
		if err != nil {
			return err
		}

		if !confirm {
			s.ClearSessionMemory(userID)
			s.rt.SendTo(receiverID, []byte("❌ Workflow cancelled."))
			return nil
		}

		sess.Confirmed = true
		sess.StepIndex = 0
		s.rt.SendTo(receiverID, []byte(wf.Questions[0].Question))
		return nil
	}

	// 2️⃣ Validate answer
	q := wf.Questions[sess.StepIndex]

	if q.Required && input == "" {
		s.rt.SendTo(receiverID, []byte("❌ This field is required."))
		return nil
	}

	if q.Validate != nil && !q.Validate(input) {
		s.rt.SendTo(receiverID, []byte(q.Invalid))
		return nil
	}

	// 3️⃣ Save answer
	sess.Answers[q.ID] = input
	sess.StepIndex++

	// 4️⃣ Finished?
	if sess.StepIndex >= len(wf.Questions) {
		s.ClearSessionMemory(userID)
		return s.ExecuteWorkflow(ctx, receiverID, wf, sess.Answers)
	}

	// 5️⃣ Next question
	s.rt.SendTo(receiverID, []byte(
		wf.Questions[sess.StepIndex].Question,
	))
	return nil
}

func (s *Service) ExecuteWorkflow(
	ctx context.Context,
	receiverID string,
	wf model.Workflow,
	answers map[string]string,
) error {

	s.rt.SendTo(receiverID, []byte(
		fmt.Sprintf("✅ Workflow %s completed!", wf.Code),
	))

	// call external service here
	return nil
}

func (s *Service) ClassifyConfirmation(
	ctx context.Context,
	input string,
) (bool, error) {

	// Fast deterministic path
	ok, decided := quickConfirm(input)
	if decided {
		return ok, nil
	}

	return s.classifyConfirmationAI(ctx, input)
}

func quickConfirm(input string) (bool, bool) {
	input = strings.ToLower(strings.TrimSpace(input))

	yes := []string{"yes", "y", "ok", "sure"}
	no := []string{"no", "n", "cancel", "stop"}

	for _, v := range yes {
		if input == v {
			return true, true
		}
	}
	for _, v := range no {
		if input == v {
			return false, true
		}
	}
	return false, false
}

func (s *Service) classifyConfirmationAI(
	ctx context.Context,
	input string,
) (bool, error) {

	resp, err := s.ai.GenerateContent(
		ctx,
		[]llms.MessageContent{
			systemMessage(s.GetWorkflowConfirmPrompt()),
			{
				Role:  llms.ChatMessageTypeHuman,
				Parts: []llms.ContentPart{llms.TextContent{Text: input}},
			},
		},
	)
	if err != nil {
		return false, err
	}

	if len(resp.Choices) == 0 {
		return false, fmt.Errorf("empty confirmation response")
	}

	var out struct {
		Confirm bool `json:"confirm"`
	}

	if err := json.Unmarshal(
		[]byte(resp.Choices[0].Content),
		&out,
	); err != nil {
		return false, err
	}

	return out.Confirm, nil
}

func (s *Service) GetWorkflowConfirmPrompt() string {
	return `
You are a confirmation classifier.

Respond ONLY in JSON:

{
  "confirm": true | false
}

Rules:
- true → user agrees clearly (yes, ok, sure)
- false → user rejects, hesitates, or is unclear
`
}
