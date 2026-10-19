package users

import (
	"Billy/agent/internal/dependencies"
	"Billy/agent/internal/i18n"
	"Billy/agent/internal/modcore/handler"
	"Billy/agent/internal/modcore/modules/utils"
	"Billy/domain/controlChannel"
	"Billy/domain/settings"
	"context"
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

func add_function_handler(ctx context.Context, h *handler.Handler, deps *dependencies.Dependencies, cd controlChannel.CommandData, df *handler.DocFunction) error {
	userID := strings.TrimSpace(cd.Args)
	_, err := strconv.Atoi(userID)
	if err != nil {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Errors.InvalidArgs", map[string]string{
				"Args": cd.Args,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	if userID == deps.Settings.Get().General.MainUserID {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID:      cd.ChatID,
			Text:        i18n.T("Users_module.Manage_function.YouCantManageMainUserPermissions"),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	if _, ok := deps.Settings.Get().Users[userID]; ok {
		return deps.ControlChannel.SendMessage(controlChannel.Message{
			ChatID: cd.ChatID,
			Text: i18n.Tf("Users_module.Add_function.UserHasAlreadyBeenAdded", map[string]string{
				"UserID": userID,
			}),
			ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
		})
	}

	if err := deps.Settings.Update(func(s *settings.SettingsRoot) {
		users := s.Users
		users[userID] = default_role_settings
		s.Users = users
	}); err != nil {
		return err
	}

	return deps.ControlChannel.SendMessage(controlChannel.Message{
		ChatID: cd.ChatID,
		Text: i18n.Tf("Users_module.Add_function.UserHasBeenAdded", map[string]string{
			"UserID": userID,
		}),
		ReplyMarkup: utils.GetDefaultKeyboard(df.Parent.BackName),
	})
}
