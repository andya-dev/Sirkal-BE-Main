package main

import (
	"fmt"

	"main/server/bot/actions"
	"main/server/bot/control"
	"main/server/bot/engine"
	"main/server/bot/mock"
	"main/server/bot/node"
)

func main() {
	actions.RegisterAll()
	control.RegisterAll()
	node.RegisterAll() // registers send_email async

	wf := mock.MockWorkflow()

	fmt.Println("Starting workflow...")
	err := engine.Execute(wf, "start", nil)
	if err != nil {
		fmt.Println("Workflow failed:", err)
	} else {
		fmt.Println("Workflow completed successfully")
	}
}
