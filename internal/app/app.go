package app

import (
	"Billy/internal/branch"
	"Billy/internal/builder"
	"Billy/internal/cli"
	"Billy/internal/session"
	"Billy/pkg/constants"
	"Billy/pkg/controlChannel"
	"Billy/pkg/errs"
	"Billy/pkg/storage"
	"fmt"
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
	s := session.Get()

	StorageInfo, err := storage.GetStorageInfoWithName(s.CloudStorageName)
	if err != nil {
		return nil, err
	}
	StorageFactory := StorageInfo.Factory

	app := &App{}

	app.storageInfo = StorageInfo

	app.storageToken = s.StorageToken

	app.storageFactory = StorageFactory

	app.storage = app.storageFactory(constants.StorageRoot, app.storageToken)

	app.branchManager = branch.NewManager(app.storage)

	app.initMenu()

	return app, nil
}

func (a *App) initMenu() {
	// Создаем меню заново, используя свежие переводы из пакета i18n
	menu := cli.NewMenu("\n ███████████   ███  ████  ████            \n▒▒███▒▒▒▒▒███ ▒▒▒  ▒▒███ ▒▒███            \n ▒███    ▒███ ████  ▒███  ▒███  █████ ████\n ▒██████████ ▒▒███  ▒███  ▒███ ▒▒███ ▒███ \n ▒███▒▒▒▒▒███ ▒███  ▒███  ▒███  ▒███ ▒███ \n ▒███    ▒███ ▒███  ▒███  ▒███  ▒███ ▒███ \n ███████████  █████ █████ █████ ▒▒███████ \n▒▒▒▒▒▒▒▒▒▒▒  ▒▒▒▒▒ ▒▒▒▒▒ ▒▒▒▒▒   ▒▒▒▒▒███ \n                                 ███ ▒███ \n                                ▒▒██████  \n                                 ▒▒▒▒▒▒  ", "Billy Builder")

	menu.Add(&cli.MenuItem{Name: "Get branches", Handler: a.getBranches})
	menu.Add(&cli.MenuItem{Name: "Add branch", Handler: a.addBranch})
	menu.Add(&cli.MenuItem{Name: "Delete branch", Handler: a.deleteBranch})
	menu.Add(&cli.MenuItem{Name: "Set Cloud Storage", Handler: a.setCloudStorage})
	menu.Add(&cli.MenuItem{Name: "About", Handler: a.about})
	menu.Add(&cli.MenuItem{Name: "Exit", Handler: a.exit})

	a.menu = menu
}

func (a *App) Run() {
	a.menu.Run()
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

	checkbotToken := func(token string) (bool, error) {
		return true, nil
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
	telegramID, err := cli.GetInputWithCheck("Enter your Telegram ID: ", "Invalid ID. Try again: ", checktelegramID)
	if err != nil {
		cli.ErrorPrefix("Failed to get Telegram ID: " + err.Error())
		return 0
	}

	// ============ EDIT =============
	controlChannelInfo := controlChannel.TelegramControlChannelInfo

	cli.InfoPrefix("Adding branch...")

	err = builder.AddBranch(a.storageInfo, a.storage, a.branchManager, branchName, controlChannelInfo, botToken, telegramID)
	if err != nil {
		cli.ErrorPrefix("Error creating branch: " + err.Error())
		cli.InfoPrefix("Restoring branch...")
		a.branchManager.Delete(branchName)
		return 0
	}
	cli.SuccessPrefix("Branch successfully created.")

	return 0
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

func (a *App) manageBranch() int {
	cli.InfoPrefix("Managing branch...")

	if err := builder.ManageBranch(a.storage); err != nil {
		cli.ErrorPrefix("Failed to manage branch: " + err.Error())
	}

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
			return false, nil
		}
		return true, nil
	}

	storageToken, err := cli.GetInputWithCheck("Cloud storage token: ", "Invalid token. Try again: ", checkToken)
	if err != nil {
		cli.ErrorPrefix("Failed to get cloud storage")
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
