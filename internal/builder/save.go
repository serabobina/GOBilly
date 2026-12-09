package builder

import (
	"Billy/domain/constants"
	"Billy/domain/scripts"
	"Billy/domain/storage"
	"Billy/internal/branch"
	"Billy/internal/cli"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func save(storage storage.CloudStorage, branch *branch.Branch, tmpDir string) error {
	if err := initSaveDir(); err != nil {
		return err
	}

	branch_save_path := filepath.Join(constants.SaveDir, branch.Name)
	branch_save_bins_path := filepath.Join(branch_save_path, constants.SaveBinDir)
	branch_save_BadUSB_path := filepath.Join(branch_save_path, constants.SaveBadUSBDir)
	branch_save_update_scripts_path := filepath.Join(branch_save_path, constants.SaveUpdateScriptsDir)

	if err := os.RemoveAll(branch_save_path); err != nil {
		return err
	}

	if err := os.MkdirAll(branch_save_path, 0755); err != nil {
		return err
	}

	if err := os.MkdirAll(branch_save_bins_path, 0755); err != nil {
		return err
	}

	if err := os.MkdirAll(branch_save_BadUSB_path, 0755); err != nil {
		return err
	}

	if err := os.MkdirAll(branch_save_update_scripts_path, 0755); err != nil {
		return err
	}

	if err := saveBins(tmpDir, branch_save_bins_path); err != nil {
		return err
	}

	if err := saveBadUSB(branch, branch_save_BadUSB_path, storage); err != nil {
		return err
	}

	if err := saveUpdateScripts(branch, branch_save_update_scripts_path, storage); err != nil {
		return err
	}

	cli.InfoPrefix(fmt.Sprintf("Created branch dir with binaries and BadUSB scripts: %s", branch_save_path))
	return nil
}

func initSaveDir() error {
	if _, err := os.Stat(constants.SaveDir); os.IsNotExist(err) {
		return os.MkdirAll(constants.SaveDir, 0755)
	}
	return nil
}

func saveBins(tmpDir string, binDir string) error {
	cli.InfoPrefix("Saving binaries...")
	sourcePathLinux := filepath.Join(tmpDir, constants.BinDir, constants.AgentFileNameLinux)
	sourcePathWindows := filepath.Join(tmpDir, constants.BinDir, constants.AgentFileNameWindows)
	outputPathLinux := filepath.Join(binDir, constants.AgentFileNameLinux)
	outputPathWindows := filepath.Join(binDir, constants.AgentFileNameWindows)

	if err := initSaveDir(); err != nil {
		return err
	}

	if err := copyPath(outputPathLinux, sourcePathLinux); err != nil {
		return err
	}
	if err := copyPath(outputPathWindows, sourcePathWindows); err != nil {
		return err
	}

	return nil
}

func saveBadUSB(branch *branch.Branch, BadUSBDir string, storage storage.CloudStorage) error {
	cli.InfoPrefix("Creating BadUSB scripts...")
	outputPathLinux := filepath.Join(BadUSBDir, fmt.Sprintf(constants.SaveBadUSBName, branch.Name, "Linux"))
	outputPathWindows := filepath.Join(BadUSBDir, fmt.Sprintf(constants.SaveBadUSBName, branch.Name, "Windows"))

	// branch.Path may carry '\' from a Windows-built config; remote paths
	// must always use '/'.
	branchBinDir := strings.ReplaceAll(branch.Path, "\\", "/") + "/" + constants.BinDir

	publicLinkLinux, err := storage.GetPublicLink(branchBinDir + "/" + constants.AgentFileNameLinux)
	if err != nil {
		return err
	}

	publicLinkWindows, err := storage.GetPublicLink(branchBinDir + "/" + constants.AgentFileNameWindows)
	if err != nil {
		return err
	}

	scriptBadUSBLinux := scripts.GetBadUSBScript(storage, publicLinkLinux, "linux")
	scriptBadUSBWindows := scripts.GetBadUSBScript(storage, publicLinkWindows, "windows")

	dstFile, err := os.Create(outputPathLinux)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	if _, err := dstFile.Write([]byte(scriptBadUSBLinux)); err != nil {
		return err
	}

	dstFile, err = os.Create(outputPathWindows)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	if _, err := dstFile.Write([]byte(scriptBadUSBWindows)); err != nil {
		return err
	}

	return nil
}

func saveUpdateScripts(branch *branch.Branch, updateScriptsDir string, storage storage.CloudStorage) error {
	cli.InfoPrefix("Creating update scripts...")

	outputPathLinux := filepath.Join(updateScriptsDir, fmt.Sprintf(constants.SaveUpdateScriptsName, branch.Name, "Linux"))
	outputPathWindows := filepath.Join(updateScriptsDir, fmt.Sprintf(constants.SaveUpdateScriptsName, branch.Name, "Windows"))

	branchBinDir := strings.ReplaceAll(branch.Path, "\\", "/") + "/" + constants.BinDir

	publicLinkLinux, err := storage.GetPublicLink(branchBinDir + "/" + constants.AgentFileNameLinux)
	if err != nil {
		return err
	}

	publicLinkWindows, err := storage.GetPublicLink(branchBinDir + "/" + constants.AgentFileNameWindows)
	if err != nil {
		return err
	}

	scriptInstallationLinux := scripts.GetUpdateData(storage, publicLinkLinux, "linux")
	scriptInstallationWindows := scripts.GetUpdateData(storage, publicLinkWindows, "windows")

	dstFile, err := os.Create(outputPathLinux)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	if _, err := dstFile.Write([]byte(scriptInstallationLinux)); err != nil {
		return err
	}

	dstFile, err = os.Create(outputPathWindows)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	if _, err := dstFile.Write([]byte(scriptInstallationWindows)); err != nil {
		return err
	}

	return nil
}

func deleteSavedBranch(branch *branch.Branch) error {
	branch_save_path := filepath.Join(constants.SaveDir, branch.Name)

	return os.RemoveAll(branch_save_path)

}
