package users

import (
	"Billy/agent/internal/modcore/handler"
)

func GetModule() *handler.Module {
	m := &handler.Module{
		Name:        "users",
		Preview:     "Users_module.Preview",
		Description: "Users_module.Description",
	}
	addUserFunc := &handler.DocFunction{
		Name:          "add_user",
		Preview:       "Users_module.Add_function.Preview",
		Documentation: "Users_module.Add_function.Documentation",
		Command:       "/add_user",
		Handler:       add_function_handler,
	}
	manageUserFunc := &handler.CallbackFunction{
		Name:    "manage_users",
		Preview: "Users_module.Manage_function.Preview",
		Handler: manage_function_handler,
	}
	m.AddDocFunction(addUserFunc)
	m.AddCallbackFunction(manageUserFunc)
	return m
}
