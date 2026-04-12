package builder

import (
	"Billy/internal/branch"
	"Billy/internal/cli"
	"Billy/internal/storage"
	"crypto/rand"
	"fmt"
	"os"
	"time"
)

type App struct {
	menu          *cli.Menu
	storage       storage.CloudStorage
	factory       storage.StorageFactory
	token         string
	branchManager *branch.Manager
}

func NewApp() (*App, error) {
	app := &App{}

	app.token = loadToken()

	app.factory = storage.NewLocalStorageFactory(StorageRoot)

	app.storage = app.factory(app.token)

	app.branchManager = branch.NewManager(app.storage)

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

	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.Info("Use 'Set Cloud Storage token' to configure")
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
		cli.Info("Use 'Set Cloud Storage token' to configure")
		return 0
	}

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to init storage: " + err.Error())
		return 0
	}

	var branchName string
	msg := "Enter branch name: "
	for {
		cli.QuestionPrefix(msg)
		fmt.Scanln(&branchName)

		if branchName == "" {
			msg = cli.ColorSprint("Branch name cannot be empty. Try again: ", cli.ErrorColor)
			continue
		}

		exists, err := a.branchManager.BranchExists(branchName)
		if err != nil {
			cli.ErrorPrefix("Failed to check branch: " + err.Error())
			return 0
		}
		if exists {
			msg = cli.ColorSprint("Branch '"+branchName+"' already exists. Try again: ", cli.ErrorColor)
			continue
		}

		break

	}

	cli.InfoPrefix("Adding branch...")

	randomPath := generateRandomPath(32)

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

	cli.SuccessPrefix("Branch successfully created.")

	return 0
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

func (a *App) deleteBranch() int {
	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.Info("Use 'Set Cloud Storage token' to configure")
		return 0
	}

	if err := a.initStorageStructure(); err != nil {
		cli.ErrorPrefix("Failed to create app: " + err.Error())
		return 0
	}

	cli.InfoPrefix("Deleting branch...")

	return 0
}

func (a *App) setCloudStorageToken() int {
	cli.QuestionPrefix("Enter Yandex OAuth token: ")
	var token string
	fmt.Scanln(&token)

	tempStorage := a.factory(token)

	if err := tempStorage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Invalid token")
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

	if err := a.storage.CheckTokenValid(); err != nil {
		cli.ErrorPrefix("Cloud storage not configured: " + err.Error())
		cli.Info("Use 'Set Cloud Storage token' to configure")
		return 0
	}

	return 0
}

func (a *App) changeCompileCommands() int {
	cli.InfoPrefix("Changing compile commands...")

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
