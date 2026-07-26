package users

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/modcore/handler"
	"Billy/pkg/controlChannel"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "users",
		Preview:     "Users_module.Preview",
		Description: "Users_module.Description",
	}
	addFunc := &handler.DocFunction{
		Name:          "add_user",
		Preview:       "Users_module.Add_function.Preview",
		Documentation: "Users_module.Add_function.Documentation",
		Command:       "/add_user",
		Handler:       add_function_handler,
	}
	m.AddDocFunction(addFunc)
	return m
}

func add_function_handler(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CommandData) error {
	return nil
}
