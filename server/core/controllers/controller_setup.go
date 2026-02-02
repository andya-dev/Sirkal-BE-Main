// app/core/controller/user_controller.go
package controllers

import (
	"main/server/core/interfaces"
)

type Controller struct {
	service interfaces.Service
}

func NewController(us interfaces.Service) *Controller {
	return &Controller{service: us}
}
