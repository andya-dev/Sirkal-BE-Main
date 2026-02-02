package control

import (
	"fmt"

	"main/server/bot/engine"
)

func RegisterAll() {
	engine.Register("if_greater", ifGreaterHandler)
	engine.Register("switch_value", switchValueHandler)
	engine.Register("merge", mergeHandler)
	engine.Register("if_array_length_gt", ifArrayLengthGtHandler)
}

// if_greater
func ifGreaterHandler(input any, params map[string]any) engine.NodeResult {
	data, ok := input.(map[string]any)
	if !ok {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	sumAny, hasSum := data["sum"]
	thresholdAny, hasThreshold := params["threshold"]

	if !hasSum || !hasThreshold {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	sum, sumOk := sumAny.(int)
	threshold, threshOk := thresholdAny.(int)

	if !sumOk || !threshOk {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	if sum > threshold {
		return engine.NodeResult{Output: input, Branch: "true"}
	}
	return engine.NodeResult{Output: input, Branch: "false"}
}

// switch_value
func switchValueHandler(input any, params map[string]any) engine.NodeResult {
	data, ok := input.(map[string]any)
	if !ok {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	keyAny, hasKey := params["key"]
	if !hasKey {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	key, keyOk := keyAny.(string)
	if !keyOk {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	valueAny, hasValue := data[key]
	if !hasValue {
		return engine.NodeResult{Output: input, Branch: "default"}
	}

	switch v := valueAny.(type) {
	case string:
		return engine.NodeResult{Output: input, Branch: v}
	case int:
		return engine.NodeResult{Output: input, Branch: fmt.Sprintf("%d", v)}
	default:
		return engine.NodeResult{Output: input, Branch: "unsupported"}
	}
}

// merge dummy
func mergeHandler(input any, params map[string]any) engine.NodeResult {
	return engine.NodeResult{Output: input, Branch: "main"}
}

// if_array_length_gt — FIXED to handle []map[string]any
func ifArrayLengthGtHandler(input any, params map[string]any) engine.NodeResult {
	data, ok := input.(map[string]any)
	if !ok {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	rowsAny, hasRows := data["rows"]
	if !hasRows {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	// Accept both []any and []map[string]any
	var rows []any
	switch r := rowsAny.(type) {
	case []any:
		rows = r
	case []map[string]any:
		rows = make([]any, len(r))
		for i := range r {
			rows[i] = r[i]
		}
	default:
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	thresholdAny, hasThreshold := params["threshold"]
	if !hasThreshold {
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	var threshold float64
	switch v := thresholdAny.(type) {
	case float64:
		threshold = v
	case int:
		threshold = float64(v)
	default:
		return engine.NodeResult{Output: input, Branch: "error"}
	}

	if float64(len(rows)) > threshold {
		return engine.NodeResult{Output: input, Branch: "true"}
	}
	return engine.NodeResult{Output: input, Branch: "false"}
}
