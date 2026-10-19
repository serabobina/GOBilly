package users

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/handler/auth"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"context"
	"fmt"
	"slices"
	"strings"
)

var default_role_settings = settings.UserSettings{
	Permissions: settings.Permissions{
		Forbidden: []string{"ALL"},
	},
}

func manage_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, cf *handler.CallbackFunction) error {
	s := deps.Settings.Get()

	markup := controlChannel.ReplyMarkup{}

	for userID := range s.Users {
		if userID == s.General.MainUserID {
			continue
		}
		if userID == cd.FromUser {
			continue
		}

		manage_user_name := utils.BuildHashedCallbackData("manage_users", userID)
		manage_user_preview := userID
		manage_user_handler := func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return manage_user(ctx, h, deps, cd, userID, cf)
		}
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    manage_user_name,
			Preview: manage_user_preview,
		})
		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name:    manage_user_name,
			Handler: manage_user_handler,
		}, handler.DefaultTTL)
	}

	text := i18n.T("Users_module.Manage_function.Description")
	if len(markup.Buttons) == 0 {
		text = i18n.T("Users_module.Manage_function.NoUsers")
	}

	markup.Buttons = append(markup.Buttons, utils.GetBackButton(cf.Parent.BackName))

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        text,
		ReplyMarkup: &markup,
	})
}

func manage_user(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
	if _, ok := editing_user_permissions.Get(userID); ok == true {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Manage_function.UserPermissionsIsAlreadyBeingModified", map[string]string{
				"UserID": userID,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
		})
	}

	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
			ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
		})
	}

	if _, ok := deps.Settings.Get().Users[userID]; !ok {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Manage_function.UserNotFound", map[string]string{
				"UserID": userID,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
		})
	}

	set_admin_role_name := utils.BuildHashedCallbackData("manage_users", "admin", userID)
	set_admin_role_preview := i18n.T("Users_module.Manage_function.AdminRole")

	set_default_role_name := utils.BuildHashedCallbackData("manage_users", "default", userID)
	set_default_role_preview := i18n.T("Users_module.Manage_function.DefaultRole")

	custom_role_name := utils.BuildHashedCallbackData("manage_users", "custom", userID)
	custom_role_preview := i18n.T("Users_module.Manage_function.CustomRole")

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: set_admin_role_name,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return set_admin_role(ctx, h, deps, cd, userID, cf)
		},
	}, handler.DefaultTTL)

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: set_default_role_name,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return set_default_role(ctx, h, deps, cd, userID, cf)
		},
	}, handler.DefaultTTL)

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: custom_role_name,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return custom_role(ctx, h, deps, cd, userID, cf)
		},
	}, handler.DefaultTTL)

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

	markup.Buttons = append(markup.Buttons, utils.GetBackButton(cf.Parent.BackName))

	user_perms := deps.Settings.Get().Users[userID].Permissions

	permissions_preview := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.Message", map[string]string{
			"UserID":      userID,
			"Permissions": permissions_preview}),
		ReplyMarkup: markup,
	})
}

func set_admin_role(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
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

	if err := deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = admin_role_settings
		s.Users = users
	}); err != nil {
		return err
	}

	user_perms := deps.Settings.Get().Users[userID].Permissions

	permissions := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.SetAdminRoleMessage", map[string]string{
			"UserID":      userID,
			"Permissions": permissions,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func set_default_role(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
			ChatID: cd.ChatID,
			Text:   i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
		})
	}

	if err := deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = default_role_settings
		s.Users = users
	}); err != nil {
		return err
	}

	user_perms := deps.Settings.Get().Users[userID].Permissions

	permissions := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.SetDefaultRoleMessage", map[string]string{
			"UserID":      userID,
			"Permissions": permissions,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func custom_role(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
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
	return change_module(ctx, h, deps, cd, userID, root_module, cf)
}

func select_module(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, m *handler.Module, flag bool, cf *handler.CallbackFunction) error {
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

	return change_module(ctx, h, deps, cd, userID, m, cf)
}

func select_function(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, name string, m *handler.Module, flag bool, cf *handler.CallbackFunction) error {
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

	return change_module(ctx, h, deps, cd, userID, m, cf)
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

func change_module(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, m *handler.Module, cf *handler.CallbackFunction) error {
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

	select_module_name := utils.BuildHashedCallbackData("manage_users", "sm", userID, m.Name, true)
	select_module_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
		"Name": "",
	})
	select_module_handler := func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
		return select_module(ctx, h, deps, cd, userID, m, true, cf)
	}

	if auth.CheckPermission(user_perms, m.Name) {
		select_module_name = utils.BuildHashedCallbackData("manage_users", "sm", userID, m.Name, false)
		select_module_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
			"Name": "",
		})
		select_module_handler = func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return select_module(ctx, h, deps, cd, userID, m, false, cf)
		}
	}

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name:    select_module_name,
		Handler: select_module_handler,
	}, handler.DefaultTTL)
	markup.Buttons = append(markup.Buttons, controlChannel.Button{
		Name:    select_module_name,
		Preview: select_module_preview,
	})

	for _, md := range m.Modules {
		status := "Users_module.Manage_function.CustomRole.Enabled"
		if !auth.CheckPermission(user_perms, md.Name) {
			status = "Users_module.Manage_function.CustomRole.Disabled"
		}
		change_module_name := utils.BuildHashedCallbackData("manage_users", "cm", userID, md.Name)
		change_module_preview := i18n.Tf(status, map[string]string{
			"Name": i18n.T(md.Preview),
		})

		change_module_handler := func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return change_module(ctx, h, deps, cd, userID, md, cf)
		}

		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name:    change_module_name,
			Handler: change_module_handler,
		}, handler.DefaultTTL)
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    change_module_name,
			Preview: change_module_preview,
		})
	}

	for _, cb := range m.CallbackFunctions {
		select_function_name := utils.BuildHashedCallbackData("manage_users", "sf", userID, cb.Name, true)
		select_function_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
			"Name": i18n.T(cb.Preview),
		})
		select_function_handler := func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return select_function(ctx, h, deps, cd, userID, cb.Name, m, true, cf)
		}

		if auth.CheckPermission(user_perms, cb.Name) {
			select_function_name = utils.BuildHashedCallbackData("manage_users", "sf", userID, cb.Name, false)
			select_function_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
				"Name": i18n.T(cb.Preview),
			})
			select_function_handler = func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				return select_function(ctx, h, deps, cd, userID, cb.Name, m, false, cf)
			}
		}

		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name:    select_function_name,
			Handler: select_function_handler,
		}, handler.DefaultTTL)
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    select_function_name,
			Preview: select_function_preview,
		})
	}

	for _, df := range m.DocFunctions {
		select_function_name := utils.BuildHashedCallbackData("manage_users", "sf", userID, df.Name, true)
		select_function_preview := i18n.Tf("Users_module.Manage_function.CustomRole.Disabled", map[string]string{
			"Name": i18n.T(df.Preview),
		})
		select_function_handler := func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return select_function(ctx, h, deps, cd, userID, df.Name, m, true, cf)
		}

		if auth.CheckPermission(user_perms, df.Name) {
			select_function_name = utils.BuildHashedCallbackData("manage_users", "sf", userID, df.Name, false)
			select_function_preview = i18n.Tf("Users_module.Manage_function.CustomRole.Enabled", map[string]string{
				"Name": i18n.T(df.Preview),
			})
			select_function_handler = func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				return select_function(ctx, h, deps, cd, userID, df.Name, m, false, cf)
			}
		}

		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name:    select_function_name,
			Handler: select_function_handler,
		}, handler.DefaultTTL)
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    select_function_name,
			Preview: select_function_preview,
		})
	}

	if m.Parent != nil {
		back_btn_name := utils.BuildHashedCallbackData("manage_users", "bk", userID, m.Name)
		h.Registry.RegisterTemporaryCallback(handler.Callback{
			Name: back_btn_name,
			Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
				return change_module(ctx, h, deps, cd, userID, m.Parent, cf)
			},
		}, handler.DefaultTTL)
		markup.Buttons = append(markup.Buttons, controlChannel.Button{
			Name:    back_btn_name,
			Preview: i18n.T("Users_module.Manage_function.CustomRole.Back"),
		})
	}

	save_btn_name := utils.BuildHashedCallbackData("manage_users", "save", userID)

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: save_btn_name,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return save_custom_role(ctx, h, deps, cd, userID, cf)
		},
	}, handler.DefaultTTL)

	cancel_btn_name := utils.BuildHashedCallbackData("manage_users", "cancel", userID)

	h.Registry.RegisterTemporaryCallback(handler.Callback{
		Name: cancel_btn_name,
		Handler: func(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData) error {
			return cancel_custom_role(ctx, deps, cd, userID, cf)
		},
	}, handler.DefaultTTL)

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

func save_custom_role(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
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

	permissions_preview := get_permissions_tree(h.Registry.RootModule, user_perms, "", true, true)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Manage_function.CustomRole.PermissionsSetted", map[string]string{
			"UserID":      userID,
			"Permissions": permissions_preview}),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
	})
}

func cancel_custom_role(ctx context.Context, deps *dependencies.Dependencies, cd controlChannel.CallbackData, userID string, cf *handler.CallbackFunction) error {
	editing_user_permissions.Delete(userID)

	return deps.ControlChannel.EditMessage(cd.MessageID, controlChannel.Message{
		ChatID:      cd.ChatID,
		Text:        i18n.T("Users_module.Manage_function.CustomRole.Cancelled"),
		ReplyMarkup: utils.GetDefaultKeyboard(cf.Parent.BackName),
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
