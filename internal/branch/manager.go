package branch

import (
	"Billy/domain/errs"
	"Billy/domain/storage"
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Manager struct {
	mu      sync.Mutex
	storage storage.CloudStorage
}

func NewManager(storage storage.CloudStorage) *Manager {
	return &Manager{storage: storage}
}

func (m *Manager) GetBranches() ([]*Branch, error) {
	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return nil, err
	}

	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	ctx := context.Background()
	if err := m.storage.Download(ctx, "config.json", tmpFile.Name()); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return nil, err
	}

	var branchesMap map[string]struct {
		Path    string
		Comment string
		Created time.Time
	}

	if err := json.Unmarshal(data, &branchesMap); err != nil {
		return nil, err
	}

	var branches []*Branch
	for name, info := range branchesMap {
		branches = append(branches, &Branch{
			Name:    name,
			Path:    info.Path,
			Comment: info.Comment,
			Created: info.Created,
		})
	}
	return branches, nil
}

func (m *Manager) BranchExists(name string) (bool, error) {
	branches, err := m.GetBranches()
	if err != nil {
		return false, err
	}
	for _, b := range branches {
		if b.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func (m *Manager) Create(branch *Branch) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	branches, err := m.GetBranches()
	if err != nil {
		return err
	}

	for _, b := range branches {
		if b.Name == branch.Name {
			return errs.ErrStorageBranchAlreadyExists
		}
	}

	branches = append(branches, branch)
	return m.save(branches)
}

func (m *Manager) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	branches, err := m.GetBranches()
	if err != nil {
		return err
	}

	found := false
	newBranches := []*Branch{}

	for _, b := range branches {
		if b.Name != name {
			newBranches = append(newBranches, b)
		} else {
			found = true
		}
	}

	if !found {
		return errs.ErrStorageInvalidBranchName
	}

	return m.save(newBranches)
}

func (m *Manager) save(branches []*Branch) error {
	branchesMap := make(map[string]interface{})
	for _, b := range branches {
		branchesMap[b.Name] = struct {
			Path    string `json:"path"`
			Comment string `json:"comment"`
			Created string `json:"created"`
		}{
			Path:    b.Path,
			Comment: b.Comment,
			Created: b.Created.Format(time.RFC3339),
		}
	}

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())

	data, err := json.MarshalIndent(branchesMap, "", "  ")
	if err != nil {
		return err
	}
	if _, err := tmpFile.Write(data); err != nil {
		return err
	}

	tmpFile.Close()

	ctx := context.Background()
	return m.storage.Upload(ctx, tmpFile.Name(), "config.json")
}
