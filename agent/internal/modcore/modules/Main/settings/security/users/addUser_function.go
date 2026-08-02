package users

import (
	"Billy/agent/internal/dependies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

type safePermissionsMap struct {
	mu    sync.RWMutex
	perms map[string]settings.Permissions
}

func (s *safePermissionsMap) Get(userID string) (settings.Permissions, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.perms[userID]
	return p, ok
}

func (s *safePermissionsMap) Set(userID string, p settings.Permissions) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.perms[userID] = p
}

func (s *safePermissionsMap) Delete(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.perms, userID)
}

var (
	editing_user_permissions = safePermissionsMap{
		perms: make(map[string]settings.Permissions),
	}
)

func add_function_handler(h *handler.Handler, deps *dependies.Dependies, cd controlChannel.CommandData) error {
	userID := strings.TrimSpace(cd.Args)
	_, err := strconv.Atoi(userID)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(),
		})
	}

	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
			ReplyMarkup: utils.GetDefaultKeyboard(),
		})
	}

	if _, ok := deps.Settings.Get().Users[userID]; ok {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Add_function.UserHasAlreadyBeenAdded", map[string]string{
				"UserID": userID,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(),
		})
	}

	set_admin_role_name := fmt.Sprintf("add_user:set_admin_role_%s", userID)
	set_admin_role_preview := i18n.T("Users_module.Manage_function.AdminRole")

	set_default_role_name := fmt.Sprintf("add_user:set_default_role_%s", userID)
	set_default_role_preview := i18n.T("Users_module.Manage_function.DefaultRole")

	custom_role_name := fmt.Sprintf("add_user:custom_role_%s", userID)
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
