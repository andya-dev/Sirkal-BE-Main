package engine

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultNodeTimeout = 30 * time.Second
	maxWorkers         = 16
	queueBufferSize    = 4096
)

func Execute(wf *Workflow, startNodeID string, initialInput any) error {
	if wf == nil {
		return fmt.Errorf("workflow is nil")
	}
	if _, exists := wf.Nodes[startNodeID]; !exists {
		return fmt.Errorf("start node %q does not exist", startNodeID)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	execCtx := &ExecutionContext{
		mu:               sync.Mutex{},
		mergeExpected:    make(map[string]int),
		mergeInitialized: make(map[string]bool),
		collected:        make(map[string][]any),
	}

	queue := make(chan Execution, queueBufferSize)
	var wg sync.WaitGroup

	// Enqueue the start node
	wg.Add(1)
	queue <- Execution{NodeID: startNodeID, Data: initialInput}

	// Start worker pool (don't add to wg - they run until queue closes)
	for i := 0; i < maxWorkers; i++ {
		go worker(execCtx, wf, queue, &wg, ctx)
	}

	// Wait for all work to complete, then close queue
	wg.Wait()
	close(queue)

	execCtx.mu.Lock()
	if len(execCtx.mergeExpected) > 0 {
		fmt.Printf("[WARN] %d unfinished merges\n", len(execCtx.mergeExpected))
	}
	execCtx.mu.Unlock()

	return nil
}

type Execution struct {
	NodeID      string
	Data        any
	IsBatchDone bool // true if this is the "done" signal from split
	BatchCount  int  // how many batch items were sent (only valid if IsBatchDone)
}

type ExecutionContext struct {
	mu               sync.Mutex
	mergeExpected    map[string]int   // how many total inputs expected for each merge
	mergeInitialized map[string]bool  // tracks if merge count has been set
	collected        map[string][]any // collected data for each merge
}

func worker(execCtx *ExecutionContext, wf *Workflow, queue chan Execution, wg *sync.WaitGroup, parentCtx context.Context) {
	for {
		select {
		case exec, ok := <-queue:
			if !ok {
				return
			}
			processNode(execCtx, wf, queue, wg, exec, parentCtx)
		case <-parentCtx.Done():
			return
		}
	}
}

func processNode(execCtx *ExecutionContext, wf *Workflow, queue chan Execution, wg *sync.WaitGroup, current Execution, parentCtx context.Context) {
	defer wg.Done() // Mark this execution as complete

	node := wf.Nodes[current.NodeID]
	if node == nil {
		fmt.Printf("[ERROR] Node %q not found\n", current.NodeID)
		return
	}

	// SPECIAL: split_in_batches
	if node.FunctionName == "split_in_batches" {
		handleSplitInBatches(execCtx, wf, queue, wg, current, node)
		return
	}

	// SPECIAL: merge
	if node.Type == "merge" {
		handleMerge(execCtx, wf, queue, wg, current, node)
		return
	}

	// NORMAL nodes
	handler, ok := getHandler(node.FunctionName)
	if !ok {
		fmt.Printf("[ERROR] No handler for %q\n", node.FunctionName)
		return
	}

	timeout := defaultNodeTimeout
	if t, ok := node.Params["timeout"].(string); ok {
		if dur, err := time.ParseDuration(t); err == nil {
			timeout = dur
		}
	}

	nodeCtx, nodeCancel := context.WithTimeout(parentCtx, timeout)
	defer nodeCancel()

	resultChan := make(chan NodeResult, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		handler(nodeCtx, current.Data, node.Params, func(res NodeResult) {
			select {
			case resultChan <- res:
			case <-nodeCtx.Done():
			}
		})
	}()

	var result NodeResult
	select {
	case res := <-resultChan:
		result = res
	case <-nodeCtx.Done():
		result = NodeResult{
			Error:  fmt.Errorf("timeout %v", timeout),
			Branch: "timeout",
		}
	}

	if result.Error != nil {
		fmt.Printf("[ERROR] %s failed: %v\n", node.ID, result.Error)
		enqueueNext(execCtx, wf, queue, wg, node.ID, nil, "error", current)
		return
	}

	branch := result.Branch
	if branch == "" {
		branch = "main"
	}

	outputStr := fmt.Sprintf("%v", result.Output)
	if len(outputStr) > 100 {
		outputStr = outputStr[:100] + "..."
	}

	fmt.Printf("NODE %-20s → branch=%-6s → output=%s\n",
		node.FunctionName, branch, outputStr)

	enqueueNext(execCtx, wf, queue, wg, node.ID, result.Output, branch, current)
}

func handleSplitInBatches(execCtx *ExecutionContext, wf *Workflow, queue chan Execution, wg *sync.WaitGroup, current Execution, node *Node) {
	data, ok := current.Data.(map[string]any)
	if !ok {
		fmt.Printf("[SPLIT ERROR] data is not map[string]any\n")
		enqueueNext(execCtx, wf, queue, wg, node.ID, current.Data, "done", current)
		return
	}

	path := "rows"
	if p, ok := node.Params["path"].(string); ok {
		path = strings.TrimPrefix(p, "$.")
	}

	itemsAny, exists := data[path]
	if !exists {
		fmt.Printf("[SPLIT ERROR] path '%s' not found\n", path)
		enqueueNext(execCtx, wf, queue, wg, node.ID, current.Data, "done", current)
		return
	}

	items, ok := itemsAny.([]any)
	if !ok {
		if itemsMaps, ok := itemsAny.([]map[string]any); ok {
			items = make([]any, len(itemsMaps))
			for i, m := range itemsMaps {
				items[i] = m
			}
		} else {
			fmt.Printf("[SPLIT ERROR] '%s' is not an array\n", path)
			enqueueNext(execCtx, wf, queue, wg, node.ID, current.Data, "done", current)
			return
		}
	}

	batchSize := 50
	if bs, ok := node.Params["batchSize"].(float64); ok {
		batchSize = int(bs)
	}

	totalBatches := (len(items) + batchSize - 1) / batchSize
	if len(items) == 0 {
		totalBatches = 0
	}

	fmt.Printf("[SPLIT] %s: creating %d batches from %d items\n", node.ID, totalBatches, len(items))

	// Send all batch items
	for pos := 0; pos < totalBatches; pos++ {
		start := pos * batchSize
		end := start + batchSize
		if end > len(items) {
			end = len(items)
		}
		batch := items[start:end]
		newOut := map[string]any{
			"current_batch": batch,
			"batch_index":   pos,
			"total_batches": totalBatches,
			"total_items":   len(items),
		}
		enqueueNext(execCtx, wf, queue, wg, node.ID, newOut, "item", current)
	}

	// Send done signal with batch count
	doneExec := Execution{
		NodeID:      "", // will be set by enqueueNext
		Data:        current.Data,
		IsBatchDone: true,
		BatchCount:  totalBatches,
	}
	enqueueNext(execCtx, wf, queue, wg, node.ID, current.Data, "done", doneExec)
}

func handleMerge(execCtx *ExecutionContext, wf *Workflow, queue chan Execution, wg *sync.WaitGroup, current Execution, node *Node) {
	execCtx.mu.Lock()
	defer execCtx.mu.Unlock()

	key := node.ID

	// If this is a batch done signal, update the expected count
	if current.IsBatchDone {
		// Calculate base count from static edges
		baseCount := getIncomingCount(wf, node.ID)
		// Adjust for batch items: instead of counting the edge once, count it N times
		// Formula: baseCount - 1 (remove item edge) + BatchCount (actual items)
		// Done is already in baseCount, so no need to add it again
		expectedCount := baseCount - 1 + current.BatchCount

		if execCtx.mergeInitialized[key] {
			// Already initialized by non-batch arrival - update the count
			fmt.Printf("[MERGE] %s: batch done signal received (late), updating expected from %d to %d (%d batches)\n",
				node.ID, execCtx.mergeExpected[key], expectedCount, current.BatchCount)
			execCtx.mergeExpected[key] = expectedCount
		} else {
			// First arrival is the done signal
			execCtx.mergeExpected[key] = expectedCount
			execCtx.mergeInitialized[key] = true
			fmt.Printf("[MERGE] %s: batch done signal received (first), expecting %d total inputs (%d batches + done + %d other)\n",
				node.ID, expectedCount, current.BatchCount, baseCount-2)
		}
	}

	// Collect this input
	execCtx.collected[key] = append(execCtx.collected[key], current.Data)

	// Check if we know the expected count yet
	expected, known := execCtx.mergeExpected[key]
	if !known {
		// We don't know the count yet - this must be a non-batch input arriving first
		// Use static count as default (will be updated when done arrives)
		expected = getIncomingCount(wf, node.ID)
		execCtx.mergeExpected[key] = expected
		execCtx.mergeInitialized[key] = true
		fmt.Printf("[MERGE] %s: first non-batch arrival, expecting %d total inputs (may be updated by batch done)\n", node.ID, expected)
	}

	collected := len(execCtx.collected[key])
	fmt.Printf("[MERGE] %s: collected %d/%d inputs\n", key, collected, expected)

	// Check if complete
	if collected >= expected {
		merged := combine(execCtx.collected[key], node.Params)
		delete(execCtx.mergeExpected, key)
		delete(execCtx.mergeInitialized, key)
		delete(execCtx.collected, key)
		fmt.Printf("[MERGE] %s: COMPLETE with %d inputs\n", node.ID, collected)
		execCtx.mu.Unlock()
		enqueueNext(execCtx, wf, queue, wg, node.ID, merged, "main", current)
		execCtx.mu.Lock()
	}
}

func getIncomingCount(wf *Workflow, targetID string) int {
	count := 0
	for _, edges := range wf.Edges {
		for _, edge := range edges {
			if edge.TargetNodeID == targetID {
				count++
			}
		}
	}
	return count
}

func enqueueNext(execCtx *ExecutionContext, wf *Workflow, queue chan Execution, wg *sync.WaitGroup, fromNodeID string, data any, branch string, context Execution) {
	for _, edge := range wf.Edges[fromNodeID] {
		if edge.SourceOutput == branch {
			wg.Add(1)
			queue <- Execution{
				NodeID:      edge.TargetNodeID,
				Data:        data,
				IsBatchDone: context.IsBatchDone && branch == "done",
				BatchCount:  context.BatchCount,
			}
		}
	}
}

func combine(inputs []any, params map[string]any) any {
	mode := "append"
	if m, ok := params["mode"].(string); ok {
		mode = m
	}

	switch mode {
	case "append":
		return inputs
	case "first":
		if len(inputs) > 0 {
			return inputs[0]
		}
	case "last":
		if len(inputs) > 0 {
			return inputs[len(inputs)-1]
		}
	default:
		merged := make(map[string]any)
		for _, in := range inputs {
			if m, ok := in.(map[string]any); ok {
				for k, v := range m {
					merged[k] = v
				}
			}
		}
		return merged
	}
	return nil
}
