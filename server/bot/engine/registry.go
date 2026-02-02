package engine

import (
	"context"
	"sync"
)

// Unified handler type — async style (callback)
type NodeHandler func(
	ctx context.Context,
	input any,
	params map[string]any,
	callback func(NodeResult),
)

var (
	mu       sync.RWMutex
	registry = map[string]NodeHandler{}
)

// Register any handler (sync or async)
func Register(name string, fn func(input any, params map[string]any) NodeResult) {
	mu.Lock()
	defer mu.Unlock()
	registry[name] = func(_ context.Context, i any, p map[string]any, cb func(NodeResult)) {
		result := fn(i, p)
		cb(result)
	}
}

func RegisterAsync(name string, fn NodeHandler) {
	mu.Lock()
	defer mu.Unlock()
	registry[name] = fn
}

// Lookup handler
func getHandler(name string) (NodeHandler, bool) {
	mu.RLock()
	fn, ok := registry[name]
	mu.RUnlock()
	return fn, ok
}
