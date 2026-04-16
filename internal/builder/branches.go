package builder

import (
	"Billy/internal/branch"
	"Billy/internal/cli"
	"Billy/internal/config"
	"Billy/internal/constants"
	"Billy/internal/encryption"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (a *App) getBranches() int {
	cli.InfoPrefix("Getting branches...")

	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.ColorPrintf("Use '%s' to configure\n", cli.InfoColor, constants.MenuSetCloudStorage)
		return 0
	}

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to init storage: " + err.Error())
		return 0
	}

	branches, err := a.branchManager.GetBranches()
	if err != nil {
		cli.ErrorPrefix("Failed to get branches: " + err.Error())
		return 0
	}

	if len(branches) == 0 {
		cli.Info("No branches found")
		return 0
	}

	cli.Info("Branches: ")
	for _, b := range branches {
		cli.ColorPrintf("  - %s", cli.CyanColor, b.Name)
		cli.ColorPrintf(" (path: %s, created: %s)\n", cli.WhiteColor, b.Path, b.Created.Format(time.RFC3339))
		if b.Comment != "" {
			cli.ColorPrintf("    Comment: %s\n", cli.WhiteColor, b.Comment)
		}
	}

	return 0
}

func (a *App) addBranch() int {
	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.ColorPrintf("Use '%s' to configure\n", cli.InfoColor, constants.MenuSetCloudStorage)
		return 0
	}

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to init storage: " + err.Error())
		return 0
	}

	checkbranchName := func(branchName string) (bool, error) {
		exists, err := a.branchManager.BranchExists(branchName)
		if err != nil {
			return false, err
		}
		return strings.TrimSpace(branchName) != "" && !exists, nil
	}
	branchName, err := cli.GetInputWithCheck("Enter branch name: ", "Branch already exists or lenght = 0. Try again: ", checkbranchName)
	if err != nil {
		cli.ErrorPrefix("Failed to get branch name: " + err.Error())
		return 0
	}

	checkbotToken := func(token string) (bool, error) {
		return true, nil // Проверка токена бота
	}
	botToken, err := cli.GetInputWithCheck("Enter Telegram bot token: ", "Invalid token. Try again: ", checkbotToken)
	if err != nil {
		cli.ErrorPrefix("Failed to get Telegram bot token: " + err.Error())
		return 0
	}

	checktelegramID := func(telegramID string) (bool, error) {
		id, err := strconv.Atoi(telegramID)
		if err != nil {
			return false, nil
		}
		return id > 0, nil
	}
	telegramID, err := cli.GetInputWithCheck("Enter your Telegram ID: ", "Invalid token. Try again: ", checktelegramID)
	if err != nil {
		cli.ErrorPrefix("Failed to get Telegram ID: " + err.Error())
		return 0
	}

	cli.InfoPrefix("Adding branch...")

	randomPath := filepath.Join(config.BranchesDir, generateRandomPath(32))

	branch := &branch.Branch{
		Name:    branchName,
		Path:    randomPath,
		Comment: "",
		Created: time.Now(),
	}

	if err := a.branchManager.Create(branch); err != nil {
		cli.ErrorPrefix("Failed to create branch: " + err.Error())
		return 0
	}

	err = a.createBranchStructure(branch.Path, botToken, telegramID)
	if err != nil {
		cli.ErrorPrefix("Failed to create branch structure: " + err.Error())
		return 0
	}

	cli.SuccessPrefix("Branch successfully created.")

	return 0
}

func (a *App) createBranchStructure(branchPath, botToken, telegramID string) error {
	tmpDir, err := os.MkdirTemp("", "billy_branch_*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	os.MkdirAll(filepath.Join(tmpDir, "bin"), 0755)
	os.MkdirAll(filepath.Join(tmpDir, "logs"), 0755)

	encryptionKeys := encryption.NewEncryptionKeys()

	branchConfig := map[string]interface{}{ // Я бы вынес
		"General": map[string]interface{}{
			"Keylogger": 0,
			"bot_token": botToken,
		},
		"Users": map[string]interface{}{
			telegramID: map[string]interface{}{
				"language": "eng",
				"permissions": map[string][]string{
					"allowed":   {"ALL"},
					"forbidden": {},
				},
			},
		},
	}

	encryptedConfig, err := encryptConfig(branchConfig, encryptionKeys.ConfigKey, encryptionKeys.Salt)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(tmpDir, config.BranchConfigFile), []byte(encryptedConfig), 0644); err != nil {
		return err
	}

	os.WriteFile(filepath.Join(tmpDir, config.LogsDir, config.LogFile), []byte{}, 0644)

	remotePath := branchPath
	return a.storage.UploadDir(tmpDir, remotePath)
}

func encryptConfig(config map[string]interface{}, key string, salt string) (string, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	encrypted, err := encryption.Encrypt(string(data), key, salt)
	if err != nil {
		return "", err
	}
	return encrypted, nil
}

func generateRandomPath(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}

func (a *App) getBranchFromList(branchMsg, ivalidbranchMsg string) (*branch.Branch, error) {
	branches, err := a.branchManager.GetBranches()

	if err != nil {
		return nil, err
	}

	cli.ColorPrintln("Branches: ", cli.CyanColor)
	for i, branch := range branches {
		cli.ColorPrintf("%d) ", cli.CyanColor, i+1)
		cli.ColorPrintf("%s\n", cli.WhiteColor, branch.Name)
	}

	check := func(input string) (bool, error) {
		choice, err := strconv.Atoi(input)

		if err != nil {
			return false, nil
		}
		return choice > 0 && choice <= len(branches), err
	}

	input, err := cli.GetInputWithCheck(branchMsg, ivalidbranchMsg, check)

	if err != nil {
		return nil, err
	}

	choice, _ := strconv.Atoi(input)

	branch := branches[choice-1]

	return branch, nil
}

func (a *App) deleteBranch() int {
	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.ColorPrintf("Use '%s' to configure\n", cli.InfoColor, constants.MenuSetCloudStorage)
		return 0
	}

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	branch, err := a.getBranchFromList("Index of branch you want to delete: ", "Invalid index. Try again: ")
	if err != nil {
		cli.ErrorPrefix("Failed to get branch: " + err.Error())
		return 0
	}

	cli.InfoPrefix("Deleting branch...")

	if err := a.branchManager.Delete(branch.Name); err != nil {
		cli.ErrorPrefix("Failed to delete branch: " + err.Error())
		return 0
	}

	if err := a.storage.Delete(branch.Path, true); err != nil {
		cli.ErrorPrefix("Failed to delete branch: " + err.Error())
		return 0
	}

	cli.SuccessPrefix(fmt.Sprintf("Branch '%s' successfully deleted.", branch.Name))
	return 0
}

func (a *App) manageBranch() int {
	cli.InfoPrefix("Managing branch...")

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.ColorPrintf("Use '%s' to configure\n", cli.InfoColor, constants.MenuSetCloudStorage)
		return 0
	}

	return 0
}
