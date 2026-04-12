package builder

import (
	"Billy/internal/cli"
	"Billy/internal/storage"
	"encoding/json"
	"os"
)

type App struct {
	menu    *cli.Menu
	storage storage.CloudStorage
}

func NewApp(storage storage.CloudStorage) (*App, error) {
	app := &App{storage: storage}

	if err := app.initStorageStructure(); err != nil {
		return nil, err
	}

	menu := cli.NewMenu(BillyGreeting, MenuTitle)

	menu.Add(&cli.MenuItem{Name: MenuGetBranches, Handler: app.getBranches})
	menu.Add(&cli.MenuItem{Name: MenuAddBranch, Handler: app.addBranch})
	menu.Add(&cli.MenuItem{Name: MenuDeleteBranch, Handler: app.deleteBranch})
	menu.Add(&cli.MenuItem{Name: MenuEditOAuth, Handler: app.editOAuth})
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

func (a *App) Run() {
	a.menu.Run()
}

func (a *App) getBranches() int {
	cli.InfoPrefix("Getting branches...")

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
	// TODO: реализовать
	return 0
}

func (a *App) deleteBranch() int {
	cli.InfoPrefix("Deleting branch...")
	// TODO: реализовать
	return 0
}

func (a *App) editOAuth() int {
	cli.InfoPrefix("Editing OAuth token...")
	// TODO: реализовать
	return 0
}

func (a *App) manageBranch() int {
	cli.InfoPrefix("Managing branch...")
	// TODO: реализовать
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
