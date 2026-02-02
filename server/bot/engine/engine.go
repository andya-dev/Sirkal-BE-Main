package engine

// Workflow is the static graph (loaded from DB)
type Workflow struct {
	ID    string
	Nodes map[string]*Node        // key = node.ID
	Edges map[string][]Connection // key = source node ID
}

// Node represents one step
type Node struct {
	ID           string
	Type         string         // trigger, action, control, merge, ...
	FunctionName string         // looks up in registry
	Params       map[string]any // JSONB in DB
}

// Connection = one outgoing edge
type Connection struct {
	SourceNodeID string
	SourceOutput string // "main", "true", "false", "item", "error", ...
	TargetNodeID string
}

// Result from any node handler
type NodeResult struct {
	Output any
	Branch string // "" defaults to "main"
	Error  error
}

// Per-execution runtime state

// Classic synchronous handler (your existing ones)
