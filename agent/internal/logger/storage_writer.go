package logger

import (
	"Billy/agent/internal/config"
	"Billy/domain/constants"
	"Billy/domain/encryption"
	"Billy/domain/storage"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type StorageWriter struct {
	mu             sync.Mutex
	buffer         *bytes.Buffer
	storage        storage.CloudStorage
	encryptionKey  string
	salt           string
	uploadInterval time.Duration
	done           chan struct{}
	closeOnce      sync.Once
	flushChan      chan struct{}
	wg             sync.WaitGroup
}

func NewStorageWriter(c *config.Config, s storage.CloudStorage) *StorageWriter {
	w := &StorageWriter{
		buffer:         &bytes.Buffer{},
		storage:        s,
		encryptionKey:  c.EncryptionKeys.LogKey,
		salt:           c.EncryptionKeys.Salt,
		uploadInterval: 2 * time.Minute,
		done:           make(chan struct{}),
		flushChan:      make(chan struct{}, 1),
	}

	w.wg.Add(1)
	go w.startUploadLoop()

	return w
}

func (w *StorageWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	n, err = w.buffer.Write(p)

	if w.buffer.Len() > 2*1024*1024 {
		select {
		case w.flushChan <- struct{}{}:
		default:
		}
	}

	return n, err
}

func (w *StorageWriter) startUploadLoop() {
	defer w.wg.Done()
	ticker := time.NewTicker(w.uploadInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.uploadNow()
		case <-w.flushChan:
			w.uploadNow()
		case <-w.done:
			w.uploadNow()
			return
		}
	}
}

func (w *StorageWriter) uploadNow() {
	w.mu.Lock()
	if w.buffer.Len() == 0 {
		w.mu.Unlock()
		return
	}

	data := make([]byte, w.buffer.Len())
	copy(data, w.buffer.Bytes())
	w.buffer.Reset()
	w.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("logs_%s.log.encrypted", timestamp)

	if err := w.compressAndUpload(data, filename); err != nil {
		w.mu.Lock()
		newLogs := w.buffer.Bytes()
		w.buffer.Reset()
		w.buffer.Write(data)
		w.buffer.Write(newLogs)
		w.mu.Unlock()
	}
}

func (w *StorageWriter) compressAndUpload(data []byte, filename string) error {
	remotePath := filepath.Join(constants.LogsDir, filename)

	var compressed bytes.Buffer
	gz := gzip.NewWriter(&compressed)
	if _, err := gz.Write(data); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}

	encrypted := compressed.String()
	encrypted, err := encryption.Encrypt(compressed.String(), w.encryptionKey, w.salt)
	if err != nil {
		return err
	}

	tmpUpload, err := os.CreateTemp("", "log_ul_*.encrypted")
	if err != nil {
		return err
	}
	defer os.Remove(tmpUpload.Name())
	defer tmpUpload.Close()

	if _, err := tmpUpload.Write([]byte(encrypted)); err != nil {
		return err
	}

	ctx := context.Background()
	return w.storage.Upload(ctx, tmpUpload.Name(), remotePath)
}

func (w *StorageWriter) Close() error {
	// Idempotent: deps.Close() is called explicitly by /selfdelete and the
	// update handler and deferred again in runOnce — a bare close(w.done)
	// would panic on the second call.
	w.closeOnce.Do(func() {
		close(w.done)
	})
	w.wg.Wait()
	return nil
}

func (w *StorageWriter) GetLogsList() ([]string, error) {
	files, err := w.storage.ListDir(constants.LogsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list remote logs: %w", err)
	}

	var logFiles []string
	for _, f := range files {
		filename := filepath.Base(f)
		if strings.HasPrefix(filename, "logs_") && strings.HasSuffix(filename, ".log.encrypted") {
			logFiles = append(logFiles, filename)
		}
	}

	return logFiles, nil
}

func (w *StorageWriter) GetLogContent(filename string) ([]byte, error) {
	remotePath := filepath.Join(constants.LogsDir, filename)

	tmpFile, err := os.CreateTemp("", "log_get_*.encrypted")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	ctx := context.Background()
	if err := w.storage.Download(ctx, remotePath, tmpFile.Name()); err != nil {
		return nil, fmt.Errorf("failed to download log file: %w", err)
	}

	encryptedData, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return nil, err
	}

	if len(encryptedData) == 0 {
		return []byte{}, nil
	}

	decrypted, err := encryption.Decrypt(string(encryptedData), w.encryptionKey, w.salt)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt log data: %w", err)
	}

	gz, err := gzip.NewReader(bytes.NewReader([]byte(decrypted)))
	if err != nil {
		return nil, fmt.Errorf("gzip reader failed: %w", err)
	}
	defer gz.Close()

	var result bytes.Buffer
	if _, err := io.Copy(&result, gz); err != nil {
		return nil, fmt.Errorf("failed to decompress log data: %w", err)
	}

	return result.Bytes(), nil
}
