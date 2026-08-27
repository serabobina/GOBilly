package errs

import "errors"

var (
	ErrStorageTokenInvalid         = errors.New("storage token is invalid")
	ErrStorageBranchAlreadyExists  = errors.New("branch already exists")
	ErrStorageBranchDoesntExist    = errors.New("branch doesn't exist")
	ErrStorageYouHaveNoBranchesYet = errors.New("you have no branches yet")
	ErrStorageInvalidBranchName    = errors.New("invalid branch name")
	ErrStorageStorageNameNotFound  = errors.New("storage name not found")

	ErrRATSandBoxDetected               = errors.New("Sandbox/VM detected, exiting silently")
	ErrRATFileLaunchedFromWrongLocation = errors.New("file was launched from the wrong location. Respawning...")

	ErrConfigIsNotConfigured = errors.New("agent is not configured: injected data is missing")

	ErrI18NLocaleNotFound = errors.New("")

	ErrControlChannelIsNotRunning          = errors.New("channel has not been run")
	ErrControlChannelAlreadyRunning        = errors.New("control channel is already running")
	ErrControlChannelInvalidChatID         = errors.New("invalid chat ID")
	ErrControlChannelCommandAlreadyExists  = errors.New("command already exists")
	ErrControlChannelCallbackAlreadyExists = errors.New("callback already exists")

	ErrModcoreUserIDNotFound    = errors.New("userID not found")
	ErrModcoreActionIsFrobidden = errors.New("action is forbidden")

	ErrMITREPersistenceAllMethodsFailed = errors.New("all methods failed")

	ErrDeviceControllerFFmpegNotFound = errors.New("ffmpeg not found")

	ErrUpdateScriptsInvalidScript = errors.New("invalid update script")
)
