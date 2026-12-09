package storage

import (
	"Billy/domain/errs"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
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

func (y *YandexStorage) normalizePath(filePath string) string {
	// ReplaceAll, not filepath.ToSlash: ToSlash is a NO-OP on Linux, so a
	// BranchPath baked by the Windows builder (with '\') would reach the
	// API verbatim and 404. ReplaceAll fixes separators on every OS.
	root := strings.ReplaceAll(y.Root, "\\", "/")
	file := strings.ReplaceAll(filePath, "\\", "/")

	fullPath := path.Clean(path.Join(root, file))

	if !strings.HasPrefix(fullPath, "/") {
		fullPath = "/" + fullPath
	}

	return fullPath
}

// resolve is normalizePath plus a containment check mirroring
// LocalStorage.resolve: a remote path built from ".." must not escape the
// storage root on the Yandex Disk account.
func (y *YandexStorage) resolve(filePath string) (string, error) {
	root := path.Clean(strings.ReplaceAll(y.Root, "\\", "/"))
	if !strings.HasPrefix(root, "/") {
		root = "/" + root
	}

	fullPath := y.normalizePath(filePath)

	if fullPath != root && !strings.HasPrefix(fullPath, root+"/") {
		return "", fmt.Errorf("path escapes storage root: %s", filePath)
	}

	return fullPath, nil
}

func (y *YandexStorage) CheckTokenValid() error {
	req, _ := http.NewRequest("GET", "https://cloud-api.yandex.net/v1/disk/", nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return errs.ErrStorageTokenInvalid
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errs.ErrStorageTokenInvalid
	}

	return nil
}

func (y *YandexStorage) ensureParentDirs(remotePath string) error {
	dir := path.Dir(remotePath)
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

func (y *YandexStorage) Upload(ctx context.Context, localPath, remotePath string) error {
	fullRemotePath, err := y.resolve(remotePath)
	if err != nil {
		return err
	}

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

	req, err := http.NewRequestWithContext(ctx, "PUT", uploadURL, file)
	if err != nil {
		return err
	}

	// Transfer client: long enough for large uploads, but bounded so a
	// half-open connection cannot pin the upload goroutine forever.
	client := &http.Client{Timeout: 30 * time.Minute}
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

	client := &http.Client{Timeout: 20 * time.Second}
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

func (y *YandexStorage) Download(ctx context.Context, remotePath, localPath string) error {
	fullRemotePath, err := y.resolve(remotePath)
	if err != nil {
		return err
	}

	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources/download?path=%s", url.QueryEscape(fullRemotePath))
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "OAuth "+y.Token)

	linkClient := &http.Client{Timeout: 20 * time.Second}
	resp, err := linkClient.Do(req)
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

	fileReq, err := http.NewRequestWithContext(ctx, "GET", result.Href, nil)
	if err != nil {
		return err
	}

	downloadClient := &http.Client{Timeout: 30 * time.Minute}
	fileResp, err := downloadClient.Do(fileReq)
	if err != nil {
		return err
	}
	defer fileResp.Body.Close()

	if fileResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(fileResp.Body, 512))
		return fmt.Errorf("file download failed with status: %d, body: %s", fileResp.StatusCode, strings.TrimSpace(string(body)))
	}

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}
	out, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, fileResp.Body)
	return err
}

func (y *YandexStorage) Delete(path string, permanently bool) error {
	fullRemotePath, err := y.resolve(path)
	if err != nil {
		return err
	}
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s&permanently=%t", url.QueryEscape(fullRemotePath), permanently)

	req, _ := http.NewRequest("DELETE", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to delete, status: %d", resp.StatusCode)
	}
	return nil
}

func (y *YandexStorage) Mkdir(path string) error {
	fullRemotePath, err := y.resolve(path)
	if err != nil {
		return err
	}
	return y.mkdirRaw(fullRemotePath)
}

func (y *YandexStorage) mkdirRaw(fullRemotePath string) error {
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("PUT", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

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

	client := &http.Client{Timeout: 20 * time.Second}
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

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

func (y *YandexStorage) IsFile(path string) (bool, error) {
	fullRemotePath := y.normalizePath(path)
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	var result struct {
		Type string `json:"type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}

	return result.Type == "file", nil
}

func (y *YandexStorage) IsDir(path string) (bool, error) {
	fullRemotePath := y.normalizePath(path)
	apiURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", url.QueryEscape(fullRemotePath))

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, nil
	}

	var result struct {
		Type string `json:"type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}

	return result.Type == "dir", nil
}

func (y *YandexStorage) GetPublicLink(path string) (string, error) {
	fullRemotePath := y.normalizePath(path)
	escapedPath := url.QueryEscape(fullRemotePath)
	client := &http.Client{Timeout: 20 * time.Second}

	publishURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources/publish?path=%s", escapedPath)
	pubReq, _ := http.NewRequest("PUT", publishURL, nil)
	pubReq.Header.Set("Authorization", "OAuth "+y.Token)

	pubResp, err := client.Do(pubReq)
	if err != nil {
		return "", fmt.Errorf("publish request failed: %w", err)
	}
	defer pubResp.Body.Close()

	if pubResp.StatusCode != http.StatusOK && pubResp.StatusCode != http.StatusAccepted {
		return "", fmt.Errorf("failed to publish, status: %d", pubResp.StatusCode)
	}

	metaURL := fmt.Sprintf("https://cloud-api.yandex.net/v1/disk/resources?path=%s", escapedPath)

	var result struct {
		PublicURL string `json:"public_url"`
	}

	for attempt := 0; attempt < 10; attempt++ {
		time.Sleep(500 * time.Millisecond)

		metaReq, _ := http.NewRequest("GET", metaURL, nil)
		metaReq.Header.Set("Authorization", "OAuth "+y.Token)

		metaResp, err := client.Do(metaReq)
		if err != nil {
			return "", fmt.Errorf("meta request failed: %w", err)
		}

		if metaResp.StatusCode != http.StatusOK {
			metaResp.Body.Close()
			return "", fmt.Errorf("failed to get metadata, status: %d", metaResp.StatusCode)
		}

		err = json.NewDecoder(metaResp.Body).Decode(&result)
		metaResp.Body.Close()
		if err != nil {
			return "", fmt.Errorf("failed to decode response: %w", err)
		}

		if result.PublicURL != "" {
			return result.PublicURL, nil
		}
	}

	return "", fmt.Errorf("public url is empty in response after retries")
}

func (y *YandexStorage) CleanTrash() error {
	apiURL := "https://cloud-api.yandex.net/v1/disk/trash/resources"

	req, _ := http.NewRequest("DELETE", apiURL, nil)
	req.Header.Set("Authorization", "OAuth "+y.Token)

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to clean trash, status: %d", resp.StatusCode)
	}
	return nil
}

func (y *YandexStorage) UploadDir(ctx context.Context, localDir, remoteDir string) error {
	entries, err := os.ReadDir(localDir)
	if err != nil {
		return err
	}

	_ = y.Mkdir(remoteDir)

	for _, entry := range entries {
		localPath := filepath.Join(localDir, entry.Name())
		// Remote paths must use '/' regardless of the builder's OS.
		remotePath := strings.ReplaceAll(remoteDir, "\\", "/") + "/" + entry.Name()

		if entry.IsDir() {
			if err := y.UploadDir(ctx, localPath, remotePath); err != nil {
				return err
			}
		} else {
			if err := y.Upload(ctx, localPath, remotePath); err != nil {
				return err
			}
		}
	}
	return nil
}

func (y *YandexStorage) GetDownloadScript(publicLink string, platform string, dst string) string {
	escapedLink := url.QueryEscape(publicLink)

	script_linux := `curl -sL "https://cloud-api.yandex.net/v1/disk/public/resources/download?public_key=%s" | grep -oP '"href":"\K[^"]+' | xargs -I {} wget -q -O /tmp/%s "{}"`
	script_windows := `$u=(Invoke-RestMethod 'https://cloud-api.yandex.net/v1/disk/public/resources/download?public_key=%s').href; Invoke-WebRequest -Uri $u -OutFile "$env:TEMP\%s"`

	if platform == "linux" {
		return fmt.Sprintf(script_linux, escapedLink, dst)
	}
	if platform == "windows" {
		return fmt.Sprintf(script_windows, escapedLink, dst)
	}
	return ""
}
