package builder

import (
	"Billy/internal/branch"
	"Billy/internal/cli"
	"Billy/internal/config"
	"Billy/internal/constants"
	"Billy/internal/settings"
	"Billy/internal/storage"
	"strconv"
)

type App struct {
	menu           *cli.Menu
	storage        storage.CloudStorage
	storagefactory storage.StorageFactory
	storagetoken   string
	branchManager  *branch.Manager
}

func NewApp() (*App, error) {
	Settings, err := settings.Get()
	if err != nil {
		return nil, err
	}

	StorageInfo, err := storage.GetStorageInfoWithName(Settings.CloudStorageName)
	if err != nil {
		return nil, err
	}
	StorageFactory := StorageInfo.Factory

	app := &App{}

	app.storagetoken = Settings.StorageToken

	app.storagefactory = StorageFactory

	app.storage = app.storagefactory(config.StorageRoot, app.storagetoken)

	app.branchManager = branch.NewManager(app.storage)

	menu := cli.NewMenu(constants.BillyGreeting, constants.MenuTitle)

	menu.Add(&cli.MenuItem{Name: constants.MenuGetBranches, Handler: app.getBranches})
	menu.Add(&cli.MenuItem{Name: constants.MenuAddBranch, Handler: app.addBranch})
	menu.Add(&cli.MenuItem{Name: constants.MenuDeleteBranch, Handler: app.deleteBranch})
	menu.Add(&cli.MenuItem{Name: constants.MenuSetCloudStorage, Handler: app.setCloudStorage})
	menu.Add(&cli.MenuItem{Name: constants.MenuManageBranch, Handler: app.manageBranch})
	menu.Add(&cli.MenuItem{Name: constants.MenuChangeCompile, Handler: app.changeCompileCommands})
	menu.Add(&cli.MenuItem{Name: constants.MenuAbout, Handler: app.about})
	menu.Add(&cli.MenuItem{Name: constants.MenuExit, Handler: app.exit})

	app.menu = menu
	return app, nil
}

func (a *App) Run() {
	a.menu.Run()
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
		tempStorage := storage.Factory(config.StorageRoot, token)

		if err := tempStorage.CheckTokenValid(); err != nil {
			return false, nil
		}
		return true, nil
	}

	CloudStorageToken, err := cli.GetInputWithCheck("Cloud storage token: ", "Invalid token. Try again: ", checkToken)
	if err != nil {
		cli.ErrorPrefix("Failed to get cloud storage")
	}

	Settings, err := settings.Get()
	if err != nil {
		cli.ErrorPrefix("Failed to sve settings")
	}

	Settings.StorageToken = CloudStorageToken
	Settings.CloudStorageName = storage.Name
	settings.Save(Settings)

	a.storagetoken = Settings.StorageToken

	a.storagefactory = storage.Factory

	a.storage = a.storagefactory(config.StorageRoot, a.storagetoken)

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
