package actions

import (
	"fmt"
	"main/server/bot/engine"
	"strings"
)

func RegisterAll() {
	engine.Register("start", startHandler)
	engine.Register("add_numbers", addNumbersHandler)
	engine.Register("to_upper", toUpperHandler)
	engine.Register("print", printHandler)
	// Add your 100 other actions here
}

func startHandler(_ any, _ map[string]any) engine.NodeResult {
	return engine.NodeResult{
		Output: map[string]any{
			"num1":  5,
			"num2":  10,
			"msg":   "hello world",
			"color": "blue",
		},
	}
}

func addNumbersHandler(input any, _ map[string]any) engine.NodeResult {
	data, ok := input.(map[string]any)
	if !ok {
		return engine.NodeResult{Output: input}
	}

	n1, _ := data["num1"].(int)
	n2, _ := data["num2"].(int)

	newData := make(map[string]any)
	for k, v := range data {
		newData[k] = v
	}
	newData["sum"] = n1 + n2

	return engine.NodeResult{Output: newData}
}

func toUpperHandler(input any, _ map[string]any) engine.NodeResult {
	data, ok := input.(map[string]any)
	if !ok {
		return engine.NodeResult{Output: input}
	}

	msg, has := data["msg"].(string)
	if !has {
		return engine.NodeResult{Output: input}
	}

	newData := make(map[string]any)
	for k, v := range data {
		newData[k] = v
	}
	newData["msg"] = strings.ToUpper(msg)

	return engine.NodeResult{Output: newData}
}

func printHandler(input any, _ map[string]any) engine.NodeResult {
	switch v := input.(type) {
	case map[string]any:
		if msg, ok := v["msg"].(string); ok {
			fmt.Printf("PRINT → %s\n", msg)
		} else {
			fmt.Printf("PRINT → %v\n", v)
		}
	case []any:
		for i, item := range v {
			if m, ok := item.(map[string]any); ok {
				if msg, ok := m["msg"].(string); ok {
					fmt.Printf("PRINT [%d] → %s\n", i+1, msg)
				}
			}
		}
	default:
		fmt.Printf("PRINT → %v\n", v)
	}
	return engine.NodeResult{Output: input}
}
