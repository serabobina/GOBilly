package users

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/handler/auth"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"fmt"
	"slices"
	"strings"
)

func manage_function_handler(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
	s := deps.Settings.Get()

	markup := controlChannel.ReplyMarkup{}

	for userID := range s.Users {
		if userID == s.General.MainUserID {
			continue
		}
		if userID == cd.FromUser {
			continue
		}

		manage_user_name := fmt.Sprintf("manage_users:%s", userID)
		manage_user_preview := userID
		manage_user_handler := func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return manage_user(h, deps, cd, userID)
		}
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    manage_user_name,
			Preview: manage_user_preview,
		})
		h.Registry.RegisterCallback(handler.Callback{
			Name:    manage_user_name,
			Handler: manage_user_handler,
		})
	}

	text := i18n.T("Users_module.Manage_function.Description")
	if len(markup.Buttons) == 0 {
		text = i18n.T("Users_module.Manage_function.NoUsers")
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        text,
		ReplyMarkup: &markup,
	})
}

func manage_user(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
			ReplyMarkup: utils.GetDefaultKeyboard(),
		})
	}

	if _, ok := deps.Settings.Get().Users[userID]; !ok {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Manage_function.UserNotFound", map[string]string{
				"UserID": userID,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(),
		})
	}

	set_admin_role_name := fmt.Sprintf("manage_users:admin_%s", userID)
	set_admin_role_preview := i18n.T("Users_module.Manage_function.AdminRole")

	set_default_role_name := fmt.Sprintf("manage_users:default_%s", userID)
	set_default_role_preview := i18n.T("Users_module.Manage_function.DefaultRole")

	custom_role_name := fmt.Sprintf("manage_users:custom_%s", userID)
	custom_role_preview := i18n.T("Users_module.Manage_function.CustomRole")

	h.Registry.RegisterCallback(handler.Callback{
		Name: set_admin_role_name,
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return set_admin_role(h, deps, cd, userID)
		},
	})

	h.Registry.RegisterCallback(handler.Callback{
		Name: set_default_role_name,
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return set_default_role(h, deps, cd, userID)
		},
	})

	h.Registry.RegisterCallback(handler.Callback{
		Name: custom_role_name,
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return custom_role(h, deps, cd, userID)
		},
	})

	markup := &controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{
			{
				Name:    set_admin_role_name,
				Preview: set_admin_role_preview,
			},
			{
				Name:    set_default_role_name,
				Preview: set_default_role_preview,
			},
			{
				Name:    custom_role_name,
				Preview: custom_role_preview,
			},
		},
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.Message", map[string]string{
			"UserID": userID,
		}),
		ReplyMarkup: markup,
	})
}

func set_admin_role(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	admin_role_settings := settings.UserSettings{
		Permissions: settings.Permissions{
			Allowed: []string{"ALL"},
		},
	}

	deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = admin_role_settings
		s.Users = users
	})

	user_perms := deps.Settings.Get().Users[userID].Permissions

	permissions := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.SetAdminRoleMessage", map[string]string{
			"UserID":      userID,
			"Permissions": permissions,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(),
	})
}

func set_default_role(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	default_role_settings := settings.UserSettings{
		Permissions: settings.Permissions{
			Forbidden: []string{"ALL"},
		},
	}

	deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = default_role_settings
		s.Users = users
	})

	user_perms := deps.Settings.Get().Users[userID].Permissions

	permissions := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.SetDefaultRoleMessage", map[string]string{
			"UserID":      userID,
			"Permissions": permissions,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(),
	})
}

func custom_role(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	if _, ok := editing_user_permissions.Get(userID); ok {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Manage_function.CustomRole.UserAlreadyEditing", map[string]string{
				"UserID": userID,
			}),
		})
	}

	s := deps.Settings.Get()
	existingUser, exists := s.Users[userID]

	var startingPerms settings.Permissions
	if exists {
		startingPerms = existingUser.Permissions
	} else {
		startingPerms = settings.Permissions{
			Allowed:   []string{},
			Forbidden: []string{"ALL"},
		}
	}

	editing_user_permissions.Set(userID, startingPerms)

	root_module := h.Registry.RootModule
	return change_module(h, deps, cd, userID, root_module)
}

func select_module(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string, m *handler.Module, flag bool) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	mod_perms := get_all_permissions(m)

	user_perms, ok := editing_user_permissions.Get(userID)
	if !ok {
		return fmt.Errorf("invalid user ID")
	}

	new_perms := settings.Permissions{
		Allowed:   []string{},
		Forbidden: []string{},
	}

	for _, p := range user_perms.Allowed {
		if !slices.Contains(mod_perms, p) {
			new_perms.Allowed = append(new_perms.Allowed, p)
		}
	}
	for _, p := range user_perms.Forbidden {
		if !slices.Contains(mod_perms, p) {
			new_perms.Forbidden = append(new_perms.Forbidden, p)
		}
	}

	if flag {
		new_perms.Allowed = append(new_perms.Allowed, mod_perms...)
		new_perms = allow_parents(new_perms, m.Parent)
	} else {
		new_perms.Forbidden = append(new_perms.Forbidden, mod_perms...)
	}

	editing_user_permissions.Set(userID, new_perms)

	return change_module(h, deps, cd, userID, m)
}

func select_function(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string, name string, m *handler.Module, flag bool) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	user_perms, ok := editing_user_permissions.Get(userID)
	if !ok {
		return fmt.Errorf("invalid user ID")
	}

	new_perms := settings.Permissions{
		Allowed:   []string{},
		Forbidden: []string{},
	}

	for _, p := range user_perms.Allowed {
		if p != name {
			new_perms.Allowed = append(new_perms.Allowed, p)
		}
	}
	for _, p := range user_perms.Forbidden {
		if p != name {
			new_perms.Forbidden = append(new_perms.Forbidden, p)
		}
	}

	if flag {
		new_perms.Allowed = append(new_perms.Allowed, name)
		new_perms = allow_parents(new_perms, m)
	} else {
		new_perms.Forbidden = append(new_perms.Forbidden, name)
	}

	editing_user_permissions.Set(userID, new_perms)

	return change_module(h, deps, cd, userID, m)
}

func allow_parents(perms settings.Permissions, m *handler.Module) settings.Permissions {
	current := m
	for current != nil {
		var newForbidden []string
		for _, p := range perms.Forbidden {
			if p != current.Name {
				newForbidden = append(newForbidden, p)
			}
		}
		perms.Forbidden = newForbidden

		if !slices.Contains(perms.Allowed, current.Name) {
			perms.Allowed = append(perms.Allowed, current.Name)
		}

		current = current.Parent
	}

	return perms
}

func change_module(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string, m *handler.Module) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	user_perms, ok := editing_user_permissions.Get(userID)
	if !ok {
		return fmt.Errorf("invalid user ID")
	}

	markup := controlChannel.ReplyMarkup{
		Buttons: []controlChannel.Button{},
	}

	select_module_name := fmt.Sprintf("manage_users:sm_%s_%s_%v", userID, m.Name, true)
	select_module_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
		"Name": "",
	})
	select_module_handler := func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
		return select_module(h, deps, cd, userID, m, true)
	}

	if auth.CheckPermission(user_perms, m.Name) {
		select_module_name = fmt.Sprintf("manage_users:sm_%s_%s_%v", userID, m.Name, false)
		select_module_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
			"Name": "",
		})
		select_module_handler = func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return select_module(h, deps, cd, userID, m, false)
		}
	}

	h.Registry.RegisterCallback(handler.Callback{
		Name:    select_module_name,
		Handler: select_module_handler,
	})
	markup.Buttons = append(markup.Buttons, controlChannel.Button{
		Name:    select_module_name,
		Preview: select_module_preview,
	})

	for _, md := range m.Modules {
		status := "Users_module.Manage_function.CustomRole.Enabled"
		if !auth.CheckPermission(user_perms, md.Name) {
			status = "Users_module.Manage_function.CustomRole.Disabled"
		}
		change_module_name := fmt.Sprintf("manage_users:cm_%s_%s", userID, md.Name)
		change_module_preview := i18n.Tf(status, map[string]string{
			"Name": i18n.T(md.Preview),
		})

		change_module_handler := func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return change_module(h, deps, cd, userID, md)
		}

		h.Registry.RegisterCallback(handler.Callback{
			Name:    change_module_name,
			Handler: change_module_handler,
		})
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    change_module_name,
			Preview: change_module_preview,
		})
	}

	for _, cb := range m.CallbackFunctions {
		select_function_name := fmt.Sprintf("manage_users:sf_%s_%s_%v", userID, cb.Name, true)
		select_function_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
			"Name": i18n.T(cb.Preview),
		})
		select_function_handler := func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return select_function(h, deps, cd, userID, cb.Name, m, true)
		}

		if auth.CheckPermission(user_perms, cb.Name) {
			select_function_name = fmt.Sprintf("manage_users:sf_%s_%s_%v", userID, cb.Name, false)
			select_function_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
				"Name": i18n.T(cb.Preview),
			})
			select_function_handler = func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
				return select_function(h, deps, cd, userID, cb.Name, m, false)
			}
		}

		h.Registry.RegisterCallback(handler.Callback{
			Name:    select_function_name,
			Handler: select_function_handler,
		})
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    select_function_name,
			Preview: select_function_preview,
		})
	}

	for _, df := range m.DocFunctions {
		select_function_name := fmt.Sprintf("manage_users:sf_%s_%s_%v", userID, df.Name, true)
		select_function_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
			"Name": i18n.T(df.Preview),
		})
		select_function_handler := func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return select_function(h, deps, cd, userID, df.Name, m, true)
		}

		if auth.CheckPermission(user_perms, df.Name) {
			select_function_name = fmt.Sprintf("manage_users:sf_%s_%s_%v", userID, df.Name, false)
			select_function_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
				"Name": i18n.T(df.Preview),
			})
			select_function_handler = func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
				return select_function(h, deps, cd, userID, df.Name, m, false)
			}
		}

		h.Registry.RegisterCallback(handler.Callback{
			Name:    select_function_name,
			Handler: select_function_handler,
		})
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    select_function_name,
			Preview: select_function_preview,
		})
	}

	if m.Parent != nil {
		back_btn_name := fmt.Sprintf("manage_users:bk:%s_%s", userID, m.Name)
		h.Registry.RegisterCallback(handler.Callback{
			Name: back_btn_name,
			Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
				return change_module(h, deps, cd, userID, m.Parent)
			},
		})
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    back_btn_name,
			Preview: i18n.T("Users_module.Manage_function.CustomRole.Back"),
		})
	}

	save_btn_name := fmt.Sprintf("manage_users:save:%s", userID)

	h.Registry.RegisterCallback(handler.Callback{
		Name: save_btn_name,
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return save_custom_role(h, deps, cd, userID)
		},
	})

	cancel_btn_name := fmt.Sprintf("manage_users:cancel:%s", userID)

	h.Registry.RegisterCallback(handler.Callback{
		Name: cancel_btn_name,
		Handler: func(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData) error {
			return cancel_custom_role(deps, cd, userID)
		},
	})

	markup.Buttons = append(markup.Buttons, controlChannel.Button{
		Name:    cancel_btn_name,
		Preview: i18n.T("Users_module.Manage_function.CustomRole.Cancel"),
	})

	markup.Buttons = append(markup.Buttons, controlChannel.Button{
		Name:    save_btn_name,
		Preview: i18n.T("Users_module.Manage_function.CustomRole.Save"),
	})

	msg := controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.Tf("Users_module.Manage_function.CustomRole.ManageModule", map[string]string{"Name": i18n.T(m.Preview)}),
		ReplyMarkup: &markup,
	}

	return deps.ControlChannel.EditMessage(cd.MessageID, msg)
}

func save_custom_role(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	user_perms, ok := editing_user_permissions.Get(userID)
	if !ok {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.CustomRole.SessionExpired"),
		})
	}

	prs := utils.NewProcesing(deps, cd.ChatID)
	prs.Send()
	defer prs.Close()

	if err := deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = settings.UserSettings{
			Permissions: user_perms,
		}
		s.Users = users
	}); err != nil {
		return err
	}

	editing_user_permissions.Delete(userID)

	user_perms = deps.Settings.Get().Users[userID].Permissions

	permissions := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.CustomRole.PermissionsSetted", map[string]string{
			"UserID":      userID,
			"Permissions": permissions}),
		ReplyMarkup: utils.GetDefaultKeyboard(),
	})
}

func cancel_custom_role(deps *dependies.Dependies, cd controlChannel.CallbackData, userID string) error {
	editing_user_permissions.Delete(userID)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Users_module.Manage_function.CustomRole.Cancelled"),
		ReplyMarkup: utils.GetDefaultKeyboard(),
	})
}

func get_all_permissions(m *handler.Module) []string {
	permissions := []string{}

	permissions = append(permissions, m.Name)
	for _, c := range m.CallbackFunctions {
		permissions = append(permissions, c.Name)
	}
	for _, d := range m.DocFunctions {
		permissions = append(permissions, d.Name)
	}
	for _, m := range m.Modules {
		permissions = append(permissions, get_all_permissions(m)...)
	}

	return permissions
}

func get_permissions_tree(m *handler.Module, perms settings.Permissions, prefix string, isLast bool, isRoot bool) string {
	var sb strings.Builder

	status := "Users_module.Manage_function.CustomRole.Disabled"
	if auth.CheckPermission(perms, m.Name) {
		status = "Users_module.Manage_function.CustomRole.Enabled"
	}
	moduleText := i18n.Tf(status, map[string]string{
		"Name": i18n.T(m.Preview),
	})

	if isRoot {
		sb.WriteString(fmt.Sprintf("%s\n", moduleText))
	} else {
		connector := "├── "
		if isLast {
			connector = "└── "
		}
		sb.WriteString(fmt.Sprintf("%s%s%s\n", prefix, connector, moduleText))

		if isLast {
			prefix += "    "
		} else {
			prefix += "│   "
		}
	}

	totalChildren := len(m.CallbackFunctions) + len(m.DocFunctions) + len(m.Modules)
	currentIndex := 0

	for _, c := range m.CallbackFunctions {
		currentIndex++
		childIsLast := currentIndex == totalChildren

		funcStatus := "Users_module.Manage_function.CustomRole.Disabled"
		if auth.CheckPermission(perms, c.Name) {
			funcStatus = "Users_module.Manage_function.CustomRole.Enabled"
		}
		funcText := i18n.Tf(funcStatus, map[string]string{
			"Name": i18n.T(c.Preview),
		})

		connector := "├── "
		if childIsLast {
			connector = "└── "
		}
		sb.WriteString(fmt.Sprintf("%s%s%s\n", prefix, connector, funcText))
	}

	for _, d := range m.DocFunctions {
		currentIndex++
		childIsLast := currentIndex == totalChildren

		funcStatus := "Users_module.Manage_function.CustomRole.Disabled"
		if auth.CheckPermission(perms, d.Name) {
			funcStatus = "Users_module.Manage_function.CustomRole.Enabled"
		}
		funcText := i18n.Tf(funcStatus, map[string]string{
			"Name": i18n.T(d.Preview),
		})

		connector := "├── "
		if childIsLast {
			connector = "└── "
		}
		sb.WriteString(fmt.Sprintf("%s%s%s\n", prefix, connector, funcText))
	}

	for _, child := range m.Modules {
		currentIndex++
		childIsLast := currentIndex == totalChildren

		sb.WriteString(get_permissions_tree(child, perms, prefix, childIsLast, false))
	}

	return sb.String()
}
