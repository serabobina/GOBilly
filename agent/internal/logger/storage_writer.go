package logger

import (
	"Billy/agent/internal/config"
	"Billy/pkg/constants"
	"Billy/pkg/encryption"
	"Billy/pkg/storage"
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	"path/filepath"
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
		go w.UploadNow()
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
			w.UploadNow()
		case <-w.done:
			w.UploadNow()
			return
		}
	}
}

func (w *StorageWriter) UploadNow() {
	w.mu.Lock()
	if w.buffer.Len() == 0 {
		w.mu.Unlock()
		return
	}

	data := w.buffer.Bytes()
	w.buffer.Reset()
	w.mu.Unlock()

	if err := w.send(data); err != nil {
		w.mu.Lock()
		oldData := w.buffer.Bytes()
		w.buffer.Reset()
		w.buffer.Write(data)
		w.buffer.Write(oldData)
		w.mu.Unlock()
	}
}

func (w *StorageWriter) send(data []byte) error {
	var compressed bytes.Buffer
	gz := gzip.NewWriter(&compressed)
	if _, err := gz.Write(data); err != nil {
		return fmt.Errorf("gzip failed: %w", err)
	}
	if err := gz.Close(); err != nil {
		return err
	}

	encrypted, err := encryption.Encrypt(compressed.String(), w.encryptionKey, w.salt)
	if err != nil {
		return fmt.Errorf("encryption failed: %w", err)
	}

	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("logs_%s.log.encrypted", timestamp)
	remotePath := filepath.Join(constants.LogsDir, filename)

	tmpFile, err := os.CreateTemp("", "log_upload_*.encrypted")
	if err != nil {
		return err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.Write([]byte(encrypted)); err != nil {
		return err
	}

	return w.storage.Upload(tmpFile.Name(), remotePath)
}

func (w *StorageWriter) Close() error {
	close(w.done)
	w.wg.Wait()
	return nil
}
