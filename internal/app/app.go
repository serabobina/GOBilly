package app

import (
	"Billy/domain/constants"
	"Billy/domain/controlChannel"
	"Billy/domain/errs"
	"Billy/domain/storage"
	"Billy/internal/branch"
	"Billy/internal/builder"
	"Billy/internal/cli"
	"Billy/internal/session"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type App struct {
	menu           *cli.Menu
	storage        storage.CloudStorage
	storageInfo    *storage.StorageInfo
	storageFactory storage.StorageFactory
	storageToken   string
	branchManager  *branch.Manager
}

func NewApp() (*App, error) {
	app := &App{}

	s := session.Get()

	if s.IsConfigured() {
		StorageInfo, err := storage.GetStorageInfoWithName(s.CloudStorageName)
		if err == nil {
			app.storageInfo = StorageInfo
			app.storageToken = s.StorageToken
			app.storageFactory = StorageInfo.Factory
			app.storage = app.storageFactory(constants.StorageRoot, app.storageToken)
			app.branchManager = branch.NewManager(app.storage)

		}
	}

	app.initMenu()

	return app, nil
}

func (a *App) initMenu() {
	menu := cli.NewMenu("\n ███████████   ███  ████  ████            \n▒▒███▒▒▒▒▒███ ▒▒▒  ▒▒███ ▒▒███            \n ▒███    ▒███ ████  ▒███  ▒███  █████ ████\n ▒██████████ ▒▒███  ▒███  ▒███ ▒▒███ ▒███ \n ▒███▒▒▒▒▒███ ▒███  ▒███  ▒███  ▒███ ▒███ \n ▒███    ▒███ ▒███  ▒███  ▒███  ▒███ ▒███ \n ███████████  █████ █████ █████ ▒▒███████ \n▒▒▒▒▒▒▒▒▒▒▒  ▒▒▒▒▒ ▒▒▒▒▒ ▒▒▒▒▒   ▒▒▒▒▒███ \n                                 ███ ▒███ \n                                ▒▒██████  \n                                 ▒▒▒▒▒▒  ", "Billy Builder")

	menu.Add(&cli.MenuItem{Name: "Get branches", Handler: a.requireSession(a.getBranches)})
	menu.Add(&cli.MenuItem{Name: "Add branch", Handler: a.requireSession(a.addBranch)})
	menu.Add(&cli.MenuItem{Name: "Delete branch", Handler: a.requireSession(a.deleteBranch)})

	menu.Add(&cli.MenuItem{Name: "Set Cloud Storage", Handler: a.setCloudStorage})
	menu.Add(&cli.MenuItem{Name: "About", Handler: a.about})
	menu.Add(&cli.MenuItem{Name: "Exit", Handler: a.exit})

	a.menu = menu
}

func (a *App) Run() {
	a.menu.Run()
}

func (a *App) requireSession(handler func() int) func() int {
	return func() int {
		s := session.Get()

		if !s.IsConfigured() {
			cli.InfoPrefix("Session is not configured. Please set up Cloud Storage first.")

			if res := a.setCloudStorage(); res != 0 {
				return res
			}
		}

		return handler()
	}
}

func (a *App) getBranches() int {
	cli.InfoPrefix("Getting branches...")

	branches, err := builder.GetBranches(a.storage, a.branchManager)

	if err != nil {
		cli.ErrorPrefix("Error getting branches: " + err.Error())
		return 0
	}

	if len(branches) == 0 {
		cli.Info("You already haven't any branches. ")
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

	branchName = validBranchName(branchName)

	cli.Info("\nAvailable control channels:")
	for i, cc := range controlChannel.AvailableControlChannels {
		cli.ColorPrintf("%d) ", cli.CyanColor, i+1)
		cli.ColorPrintf("%s    %s\n", cli.WhiteColor, cc.Name, cc.Description)
	}

	checkChannelIndex := func(input string) (bool, error) {
		choice, err := strconv.Atoi(input)
		if err != nil {
			return false, nil
		}
		return choice > 0 && choice <= len(controlChannel.AvailableControlChannels), nil
	}

	choice, err := cli.GetInputWithCheck("Index of control channel: ", "Invalid index. Try again: ", checkChannelIndex)
	if err != nil {
		cli.ErrorPrefix("Failed to get control channel: " + err.Error())
		return 0
	}
	index, _ := strconv.Atoi(choice)

	controlChannelInfo := controlChannel.AvailableControlChannels[index-1]

	checkControlChannelToken := func(token string) (bool, error) {
		return strings.TrimSpace(token) != "", nil
	}
	controlChannelToken, err := cli.GetInputWithCheck(fmt.Sprintf("Enter %s token: ", controlChannelInfo.Name), "Invalid token. Try again: ", checkControlChannelToken)
	if err != nil {
		cli.ErrorPrefix("Failed to get token: " + err.Error())
		return 0
	}

	checkUserID := func(userID string) (bool, error) {
		return strings.TrimSpace(userID) != "", nil
	}
	userID, err := cli.GetInputWithCheck(fmt.Sprintf("Enter your user ID for %s (e.g. Telegram ID): ", controlChannelInfo.Name), "Invalid ID. Try again: ", checkUserID)
	if err != nil {
		cli.ErrorPrefix("Failed to get User ID: " + err.Error())
		return 0
	}

	var proxyURL string
	useProxy, err := cli.AskYesNo("Do you want to use a proxy for this channel?")
	if err != nil {
		cli.ErrorPrefix("Failed to read input: " + err.Error())
		return 0
	}

	if useProxy {
		cli.InfoPrefix("Proxy format: http://user:password@ip:port or http://ip:port")

		checkProxyURL := func(input string) (bool, error) {
			input = strings.TrimSpace(input)
			if input == "" {
				return false, nil
			}
			u, err := url.Parse(input)
			if err != nil || u.Scheme == "" || u.Host == "" {
				return false, nil
			}
			return u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "socks5", nil
		}

		proxyURL, err = cli.GetInputWithCheck("Enter proxy URL: ", "Invalid proxy format. Try again: ", checkProxyURL)
		if err != nil {
			cli.ErrorPrefix("Failed to get proxy URL: " + err.Error())
			return 0
		}
	}

	obfuscateBin, err := cli.AskYesNo("Do you want to obfuscate binary file with Garble (not recommened)?")
	if err != nil {
		cli.ErrorPrefix("Failed to read input: " + err.Error())
		return 0
	}

	cli.InfoPrefix("Adding branch...")

	err = builder.AddBranch(a.storageInfo, a.storage, a.branchManager, branchName, controlChannelInfo, controlChannelToken, userID, proxyURL, obfuscateBin)
	if err != nil {
		cli.ErrorPrefix("Error creating branch: " + err.Error())
		cli.InfoPrefix("Restoring branch...")
		a.branchManager.Delete(branchName)
		return 0
	}
	cli.SuccessPrefix("Branch successfully created.")

	return 0
}

func validBranchName(branchName string) string {
	reg := regexp.MustCompile(`(?i)[^a-zа-я0-9_]`)

	sanitized := reg.ReplaceAllString(branchName, "_")

	runes := []rune(sanitized)
	if len(runes) > 100 {
		return string(runes[:100])
	}

	return sanitized
}

func (a *App) deleteBranch() int {
	branch, err := a.getBranchFromList("Index of branch you want to delete: ", "Invalid index. Try again: ")
	if err != nil {
		cli.ErrorPrefix("Failed to get branch: " + err.Error())
		return 0
	}

	cli.InfoPrefix("Deleting branch...")

	if err := builder.DeleteBranch(a.storage, a.branchManager, branch.Name); err != nil {
		cli.ErrorPrefix("Failed to delete branch: " + err.Error())
		return 0
	}

	cli.SuccessPrefix(fmt.Sprintf("Branch '%s' successfully deleted.", branch.Name))
	return 0
}

func (a *App) setCloudStorage() int {
	cli.Info("Available storages:")
	for i, s := range storage.AvailableStorages {
		cli.ColorPrintf("%d) ", cli.CyanColor, i+1)
		cli.ColorPrintf("%s    %s\n", cli.WhiteColor, s.Name, s.Description)
	}

	checkStorageName := func(input string) (bool, error) {
		choice, err := strconv.Atoi(input)

		if err != nil {
			return false, nil
		}
		return choice > 0 && choice <= len(storage.AvailableStorages), err
	}

	choice, err := cli.GetInputWithCheck("Index of cloud storage: ", "Invalid index. Try again: ", checkStorageName)
	if err != nil {
		cli.ErrorPrefix("Failed to get cloud storage")
	}
	index, _ := strconv.Atoi(choice)

	storage := storage.AvailableStorages[index-1]

	checkToken := func(token string) (bool, error) {
		tempStorage := storage.Factory(constants.StorageRoot, token)

		if err := tempStorage.CheckTokenValid(); err != nil {
			return false, err
		}
		return true, nil
	}

	storageToken, err := cli.GetInputWithCheck("Cloud storage token: ", "Invalid token. Try again: ", checkToken)
	if err != nil {
		cli.ErrorPrefix("Failed to get cloud storage: " + err.Error())
		return 0
	}

	err = builder.SetCloudStorage(storageToken, storage.Name)

	if err != nil {
		cli.ErrorPrefix("Failed to set cloud storage: " + err.Error())
		return 0
	}
	a.storageToken = storageToken

	a.storageFactory = storage.Factory

	a.storage = a.storageFactory(constants.StorageRoot, a.storageToken)

	a.branchManager = branch.NewManager(a.storage)

	a.storageInfo = &storage

	builder.InitStorageStructure(a.storage)

	cli.SuccessPrefix("Cloud storage token saved...")
	return 0
}

func (a *App) about() int {
	cli.Info("Billy Builder v0.1")
	cli.Info("RAT builder for Billy project")
	return 0
}

func (a *App) exit() int {
	cli.InfoPrefix("Goodbye!")
	return 1
}

func (a *App) getBranchFromList(branchMsg, ivalidbranchMsg string) (*branch.Branch, error) {
	branches, err := a.branchManager.GetBranches()

	if err != nil {
		return nil, err
	}

	if len(branches) == 0 {
		return nil, errs.ErrStorageYouHaveNoBranchesYet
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
