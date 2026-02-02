package services

import (
	"fmt"
	"main/server/core/model"
	"strconv"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

func systemMessage(text string) llms.MessageContent {
	return llms.MessageContent{
		Role:  llms.ChatMessageTypeSystem,
		Parts: []llms.ContentPart{llms.TextContent{Text: text}},
	}
}

func humanMessageWithScope(
	userMsg string,
	workflows string,
	scope *model.UserScope,
) llms.MessageContent {

	scopeText := buildUserScopeText(scope)

	return llms.MessageContent{
		Role: llms.ChatMessageTypeHuman,
		Parts: []llms.ContentPart{
			llms.TextContent{
				Text: fmt.Sprintf(
					`User message:
%s

Available workflows:
%s

User context:
%s
`,
					userMsg,
					workflows,
					scopeText,
				),
			},
		},
	}
}

func detectWorkflowByNumber(
	input string,
	workflows []model.Workflow,
) (*model.Workflow, bool) {

	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil {
		return nil, false
	}

	if n <= 0 || n > len(workflows) {
		return nil, false
	}

	return &workflows[n-1], true
}

func detectWorkflowByText(
	input string,
	workflows []model.Workflow,
) (*model.Workflow, bool) {

	input = strings.ToLower(input)

	for _, wf := range workflows {
		if strings.Contains(input, strings.ToLower(wf.Code)) ||
			strings.Contains(input, strings.ToLower(wf.Description)) {
			return &wf, true
		}
	}

	return nil, false
}

func (s *Service) sendError(receiverID string) {
	s.rt.SendTo(
		receiverID,
		[]byte("Something went wrong processing your request. Please try again later."),
	)
}

func findWorkflowByID(
	id int,
	workflows []model.Workflow,
) (model.Workflow, bool) {

	for _, wf := range workflows {
		if wf.ID == id {
			return wf, true
		}
	}
	return model.Workflow{}, false
}

func buildUserScopeText(scope *model.UserScope) string {
	if scope == nil {
		return "No prior user context."
	}

	var sb strings.Builder

	// Knowledge
	sb.WriteString("Knowledge:\n")
	sb.WriteString(scope.Knowledge.Summary())
	sb.WriteString("\n")

	// Activity
	if len(scope.Activity) > 0 {
		sb.WriteString("Recent activity:\n")
		for i := 0; i < len(scope.Activity) && i < 5; i++ {
			sb.WriteString("- ")
			sb.WriteString(scope.Activity[i].Summary())
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	// Workflow history
	if len(scope.WorkflowHistory) > 0 {
		sb.WriteString("Workflow history:\n")
		sb.WriteString(summarizeWorkflowHistory(scope.WorkflowHistory))
	}

	return sb.String()
}

func summarizeWorkflowHistory(h []model.WorkflowAction) string {
	max := 5
	if len(h) < max {
		max = len(h)
	}

	var sb strings.Builder
	for i := 0; i < max; i++ {
		sb.WriteString(fmt.Sprintf(
			"- %s (%s)\n",
			h[i].WorkflowCode,
			h[i].CreatedAt.Format("2006-01-02"),
		))
	}

	return sb.String()
}
