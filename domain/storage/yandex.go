package storage

import (
	"Billy/domain/errs"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type YandexStorage struct {
	Root  string
	Token string
}

var YandexStorageInfo = StorageInfo{
	Name:        "YandexDisk",
	Description: "Yandex Disk REST API Storage",
	Factory:     YandexStorageFactory,
}

func NewYandexStorage(root, token string) *YandexStorage {
	return &YandexStorage{Root: root, Token: token}
}

func YandexStorageFactory(root, token string) CloudStorage {
	return NewYandexStorage(root, token)
}

func (y *YandexStorage) GetToken() string { return y.Token }

func (y *YandexStorage) normalizePath(path string) string {
	fullPath := filepath.ToSlash(filepath.Join(y.Root, path))
	if !strings.HasPrefix(fullPath, "/") {
		fullPath = "/" + fullPath
	}
	return fullPath
}

func (y *YandexStorage) CheckTokenValid() error {
	req, _ := http.NewRequest("GET", "https://cloud-api.yandex.net/v1/disk/", nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		return errs.ErrStorageTokenInvalid
	}
	return nil
}

func (y *YandexStorage) ensureParentDirs(remotePath string) error {
	dir := filepath.Dir(remotePath)
	if dir == "." || dir == "/" || dir == "" {
		return nil
	}

	parts := strings.Split(strings.Trim(dir, "/"), "/")
	current := ""

	for _, part := range parts {
		current += "/" + part
		_ = y.mkdirRaw(current)
	}

	return nil
}

func (y *YandexStorage) Upload(localPath, remotePath string) error {
	fullRemotePath := y.normalizePath(remotePath)

	// Автоматически создаем все родительские папки перед загрузкой
	_ = y.ensureParentDirs(fullRemotePath)

	uploadURL, err := y.getUploadLink(fullRemotePath)
	if err != nil {
		return err
	}

	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	req, err := http.NewRequest("PUT", uploadURL, file)
	if err != nil {
		return err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to upload file, status: %d", resp.StatusCode)
	}

	return nil
}

func (y *YandexStorage) getUploadLink(remotePath string) (string, error) {
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources/upload?path=%s&overwrite=true", url.QueryEscape(remotePath))
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get upload link failed with status: %d", resp.StatusCode)
	}

	var result struct {
		Href string `json:"href"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.Href, nil
}

func (y *YandexStorage) Download(remotePath, localPath string) error {
	fullRemotePath := y.normalizePath(remotePath)

	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources/download?path=%s", url.QueryEscape(fullRemotePath))
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download link request failed with status: %d", resp.StatusCode)
	}

	var result struct {
		Href string `json:"href"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	fileResp, err := http.Get(result.Href)
	if err != nil {
		return err
	}
	defer fileResp.Body.Close()

	os.MkdirAll(filepath.Dir(localPath), 0755)
	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, fileResp.Body)
	return err
}

func (y *YandexStorage) Delete(path string, permanently bool) error {
	fullRemotePath := y.normalizePath(path)
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s&permanently=%t", url.QueryEscape(fullRemotePath), permanently)

	req, _ := http.NewRequest("DELETE", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to delete, status: %d", resp.StatusCode)
	}
	return nil
}

func (y *YandexStorage) Mkdir(path string) error {
	fullRemotePath := y.normalizePath(path)
	return y.mkdirRaw(fullRemotePath)
}

func (y *YandexStorage) mkdirRaw(fullRemotePath string) error {
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("PUT", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 201 Created — создана, 409 Conflict — уже существует (игнорируем как не ошибку)
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		return fmt.Errorf("failed to mkdir, status: %d", resp.StatusCode)
	}

	return nil
}

func (y *YandexStorage) ListDir(path string) ([]string, error) {
	fullRemotePath := y.normalizePath(path)
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s&limit=1000", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("listdir failed with status: %d", resp.StatusCode)
	}

	var result struct {
		Embedded struct {
			Items []struct {
				Name string `json:"name"`
			} `json:"items"`
		} `json:"_embedded"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var names []string
	for _, item := range result.Embedded.Items {
		names = append(names, item.Name)
	}

	return names, nil
}

func (y *YandexStorage) Exists(path string) (bool, error) {
	fullRemotePath := y.normalizePath(path)
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

func (y *YandexStorage) IsFile(path string) (bool, error) {
	return y.Exists(path)
}

func (y *YandexStorage) IsDir(path string) (bool, error) {
	return y.Exists(path)
}

func (y *YandexStorage) GetPublicLink(path string) (string, error) { return "", nil }
func (y *YandexStorage) CleanTrash() error                         { return nil }

func (y *YandexStorage) UploadDir(localDir, remoteDir string) error {
	entries, err := os.ReadDir(localDir)
	if err != nil {
		return err
	}

	_ = y.Mkdir(remoteDir)

	for _, entry := range entries {
		localPath := filepath.Join(localDir, entry.Name())
		remotePath := filepath.Join(remoteDir, entry.Name())

		if entry.IsDir() {
			if err := y.UploadDir(localPath, remotePath); err != nil {
				return err
			}
		} else {
			if err := y.Upload(localPath, remotePath); err != nil {
				return err
			}
		}
	}
	return nil
}
