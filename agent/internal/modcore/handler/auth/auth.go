package auth

import (
	"Billy/domain/errs"
	"Billy/domain/settings"
	"strings"
)

func CheckAccess(Settings *settings.Settings, userID, actionName string) error {
	s := Settings.Get()

	users := &s.Users

	UserSettings, exists := (*users)[userID]
	if !exists {
		return errs.ErrModcoreUserIDNotFound
	}

	if !CheckPermission(UserSettings.Permissions, get_permission(actionName)) {
		return errs.ErrModcoreActionIsFrobidden
	}
	return nil
}

func get_permission(actionName string) string {
	perm := actionName
	if strings.Contains(actionName, ":") {
		perm = strings.Split(actionName, ":")[0]
	}
	return perm
}

func CheckPermission(perms settings.Permissions, perrmission string) bool {
	allowed := perms.Allowed
	forbidden := perms.Forbidden

	for _, p := range forbidden {
		if p == perrmission {
			return false
		}
	}

	for _, p := range allowed {
		if p == perrmission {
			return true
		}
	}

	for _, p := range allowed {
		if p == "ALL" {
			return true
		}
	}

	return false
}
