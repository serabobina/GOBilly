package encryption

import (
	"crypto/rand"
	"encoding/json"
)

type EncryptionKeys struct {
	SettingsKey  string
	LogKey       string
	KeyloggerKey string
	Salt         string
}

func NewEncryptionKeys() *EncryptionKeys {
	return &EncryptionKeys{
		SettingsKey:  generateRandomString(24),
		LogKey:       generateRandomString(24),
		KeyloggerKey: generateRandomString(24),
		Salt:         generateRandomString(24) + "_Billy_is_the_best!",
	}
}

func (e *EncryptionKeys) GetWithJson() ([]byte, error) {
	return json.Marshal(e)
}

func generateRandomString(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	rand.Read(b)
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b)
}
