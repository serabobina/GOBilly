package auth

import (
	"Billy/pkg/errs"
	"Billy/pkg/settings"
)

func CheckAccess(Settings *settings.Settings, userID, actionName string) error {
	s := Settings.Get()

	users := &s.Users

	UserSettings, exists := (*users)[userID]
	if !exists {
		return errs.ErrModcoreUserIDNotFound
	}

	if !check_permission(&UserSettings, actionName) {
		return errs.ErrModcoreActionIsFrobidden
	}
	return nil
}

func check_permission(UserSettings *settings.UserSettings, actionName string) bool {
	allowed := UserSettings.Permissions.Allowed
	forbidden := UserSettings.Permissions.Forbidden

	for _, action := range forbidden {
		if action == actionName {
			return false
		}
	}

	for _, action := range allowed {
		if action == actionName {
			return true
		}
	}

	for _, action := range allowed {
		if action == "ALL" {
			return true
		}
	}

	return false
}
