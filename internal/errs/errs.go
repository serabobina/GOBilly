package errs

import "errors"

var (
	ErrStorageTokenInvalid         = errors.New("storage token is invalid")
	ErrStorageBranchAlreadyExists  = errors.New("branch already exists")
	ErrStorageBranchDoesntExist    = errors.New("branch doesn't exist")
	ErrStorageYouHaveNoBranchesYet = errors.New("you have no branches yet")
	ErrStorageInvalidBranchName    = errors.New("invalid branch name")
	ErrStorageStorageNameNotFound  = errors.New("storage name not found")

	ErrI18NLocaleNotFound = errors.New("")
)
