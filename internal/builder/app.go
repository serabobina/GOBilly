package builder

import (
	"Billy/internal/cli"
	"Billy/internal/storage"
	"encoding/json"
	"fmt"
	"os"
)

type App struct {
	menu    *cli.Menu
	storage storage.CloudStorage
	factory storage.StorageFactory
	token   string
}

func NewApp() (*App, error) {
	app := &App{}

	app.token = loadToken()

	app.factory = storage.NewLocalStorageFactory(StorageRoot)

	app.storage = app.factory(app.token)

	menu := cli.NewMenu(BillyGreeting, MenuTitle)

	menu.Add(&cli.MenuItem{Name: MenuGetBranches, Handler: app.getBranches})
	menu.Add(&cli.MenuItem{Name: MenuAddBranch, Handler: app.addBranch})
	menu.Add(&cli.MenuItem{Name: MenuDeleteBranch, Handler: app.deleteBranch})
	menu.Add(&cli.MenuItem{Name: MenuSetCloudStorageToken, Handler: app.setCloudStorageToken})
	menu.Add(&cli.MenuItem{Name: MenuManageBranch, Handler: app.manageBranch})
	menu.Add(&cli.MenuItem{Name: MenuChangeCompile, Handler: app.changeCompileCommands})
	menu.Add(&cli.MenuItem{Name: MenuAbout, Handler: app.about})
	menu.Add(&cli.MenuItem{Name: MenuExit, Handler: app.exit})

	app.menu = menu
	return app, nil
}

func (a *App) initStorageStructure() error {
	exists, err := a.storage.Exists("branches")
	if err != nil {
		return err
	}
	if !exists {
		if err := a.storage.Mkdir("branches"); err != nil {
			return err
		}
	}

	exists, err = a.storage.Exists(MainConfigFile)
	if err != nil {
		return err
	}

	if !exists {
		tmpFile, err := os.CreateTemp("", "config-*.json")
		if err != nil {
			return err
		}
		defer os.Remove(tmpFile.Name())
		defer tmpFile.Close()

		if _, err := tmpFile.Write([]byte("{}")); err != nil {
			return err
		}

		if err := a.storage.Upload(tmpFile.Name(), MainConfigFile); err != nil {
			return err
		}
	}

	return nil
}

func loadToken() string {
	data, err := os.ReadFile(CloudStorageToken)
	if err != nil {
		return ""
	}
	return string(data)
}

func (a *App) Run() {
	a.menu.Run()
}

func (a *App) getBranches() int {
	cli.InfoPrefix("Getting branches...")

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	tmpFile, err := os.CreateTemp("", "config-*.json")

	if err != nil {
		cli.ErrorPrefix("Failed to create temp file: " + err.Error())
		return 0
	}

	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if err := a.storage.Download(MainConfigFile, tmpFile.Name()); err != nil {
		cli.ErrorPrefix("Failed to download config: " + err.Error())
		return 0
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		cli.ErrorPrefix("Failed to read config: " + err.Error())
		return 0
	}

	var branches map[string]struct {
		Path    string `json:"path"`
		Comment string `json:"comment"`
		Created string `json:"created"`
	}

	if err := json.Unmarshal(data, &branches); err != nil {
		cli.ErrorPrefix("Failed to parse config: " + err.Error())
		return 0
	}

	if len(branches) == 0 {
		cli.Info("No branches found")
		return 0
	}

	cli.Info("Branches: ")
	for name, info := range branches {
		cli.ColorPrintf("  - %s", cli.CyanColor, name)
		cli.ColorPrintf(" (path: %s, created: %s)\n", cli.WhiteColor, info.Path, info.Created)
		if info.Comment != "" {
			cli.ColorPrintf("    Comment: %s\n", cli.WhiteColor, info.Comment)
		}
	}

	return 0
}

func (a *App) addBranch() int {
	cli.InfoPrefix("Adding branch...")

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	return 0
}

func (a *App) deleteBranch() int {
	cli.InfoPrefix("Deleting branch...")

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	return 0
}

func (a *App) setCloudStorageToken() int {
	cli.QuestionPrefix("Enter Yandex OAuth token: ")
	var token string
	fmt.Scanln(&token)

	tempStorage := a.factory(token)

	if err := tempStorage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Invalid token: " + err.Error())
		return 0
	}

	if err := os.WriteFile(CloudStorageToken, []byte(token), 0600); err != nil {
		cli.ErrorPrefix("Failed to save token: " + err.Error())
		return 0
	}

	a.storage = a.factory(token)

	cli.SuccessPrefix("Cloud storage token saved...")
	return 0
}

func (a *App) manageBranch() int {
	cli.InfoPrefix("Managing branch...")

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	return 0
}

func (a *App) changeCompileCommands() int {
	cli.InfoPrefix("Changing compile commands...")
	// TODO: реализовать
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
