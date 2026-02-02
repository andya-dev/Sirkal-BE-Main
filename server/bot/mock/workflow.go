package mock

import "main/server/bot/engine"

// MockWorkflow creates a realistic daily active users report workflow
func MockWorkflow() *engine.Workflow {
	return &engine.Workflow{
		ID: "wkf_daily_active_users_v1",

		Nodes: map[string]*engine.Node{

			"start": {
				ID:           "start",
				Type:         "trigger",
				FunctionName: "schedule",
				Params: map[string]any{
					"cron":     "0 9 * * *",
					"timezone": "Europe/Berlin",
					"enabled":  true,
					"timeout":  "1m",
				},
			},

			"fetch_users": {
				ID:           "fetch_users",
				Type:         "action",
				FunctionName: "postgres_query",
				Params: map[string]any{
					"connection": "prod-db",
					"query":      "SELECT id, email, name, company, last_login FROM users WHERE active = true AND last_login >= NOW() - INTERVAL '7 days' ORDER BY last_login DESC",
					"timeout":    "45s",
				},
			},

			"check_has_users": {
				ID:           "check_has_users",
				Type:         "control",
				FunctionName: "if_array_length_gt",
				Params: map[string]any{
					"path":      "rows", // ← no $, matches fake output key
					"threshold": 0,
					"timeout":   "5s",
				},
			},

			"split_batches": {
				ID:           "split_batches",
				Type:         "control",
				FunctionName: "split_in_batches",
				Params: map[string]any{
					"path":      "rows", // ← no $, matches fake output
					"batchSize": 50,
					"batchKey":  "current_batch",
				},
			},

			"send_email_batch": {
				ID:           "send_email_batch",
				Type:         "action",
				FunctionName: "send_email",
				Params: map[string]any{
					"from":       "reports@company.com",
					"subject":    "Your Weekly Activity Update",
					"templateId": "weekly_active_users",
					"toExpr":     "{{ $json.current_batch | map('email') | join(',') }}",
					"timeout":    "90s",
				},
			},

			"post_slack_summary": {
				ID:           "post_slack_summary",
				Type:         "action",
				FunctionName: "send_slack_message",
				Params: map[string]any{
					"channel": "#team-performance",
					"text":    "Weekly stats: Active users: {{ $json.rows.length }} Batches processed: {{ $json.batch_count | default(0) }}",
					"timeout": "20s",
				},
			},

			"merge_notifications": {
				ID:           "merge_notifications",
				Type:         "merge",
				FunctionName: "merge",
				Params: map[string]any{
					"mode":    "append",
					"timeout": "5m",
					// NO "waitFor" needed — engine counts incoming edges automatically
				},
			},

			"send_final_report": {
				ID:           "send_final_report",
				Type:         "action",
				FunctionName: "send_email",
				Params: map[string]any{
					"to":      "executives@company.com",
					"subject": "Weekly Active Users Report – Completed",
					"body":    "Total active users: {{ $json.rows.length }} Batches sent: {{ $json.batch_count | default(0) }} All notifications delivered.",
					"timeout": "45s",
				},
			},

			"alert_no_activity": {
				ID:           "alert_no_activity",
				Type:         "action",
				FunctionName: "send_slack_alert",
				Params: map[string]any{
					"channel":  "#alerts-critical",
					"text":     "WARNING: No active users in the last 7 days!",
					"severity": "high",
				},
			},

			"log_error": {
				ID:           "log_error",
				Type:         "action",
				FunctionName: "log_error",
				Params: map[string]any{
					"level":   "error",
					"message": "Workflow error at node {{ $node.current }}: {{ $error.message }}",
				},
			},
		},

		Edges: map[string][]engine.Connection{

			"start": {
				{SourceOutput: "main", TargetNodeID: "fetch_users"},
			},

			"fetch_users": {
				{SourceOutput: "main", TargetNodeID: "check_has_users"},
				{SourceOutput: "error", TargetNodeID: "log_error"},
			},

			"check_has_users": {
				{SourceOutput: "true", TargetNodeID: "split_batches"},
				{SourceOutput: "true", TargetNodeID: "post_slack_summary"}, // parallel Slack
				{SourceOutput: "false", TargetNodeID: "alert_no_activity"},
				{SourceOutput: "error", TargetNodeID: "log_error"},
			},

			"split_batches": {
				{SourceOutput: "item", TargetNodeID: "send_email_batch"},
				{SourceOutput: "done", TargetNodeID: "merge_notifications"},
				{SourceOutput: "error", TargetNodeID: "log_error"},
			},

			"send_email_batch": {
				{SourceOutput: "main", TargetNodeID: "merge_notifications"},
				{SourceOutput: "error", TargetNodeID: "log_error"},
			},

			"post_slack_summary": {
				{SourceOutput: "main", TargetNodeID: "merge_notifications"},
				{SourceOutput: "error", TargetNodeID: "log_error"},
			},

			"merge_notifications": {
				{SourceOutput: "main", TargetNodeID: "send_final_report"},
			},

			"alert_no_activity": {
				{SourceOutput: "main", TargetNodeID: "log_error"},
			},
		},
	}
}
