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
		Salt:         generateRandomString(32),
	}
}

func (e *EncryptionKeys) GetWithJson() ([]byte, error) {
	return json.Marshal(e)
}

func generateRandomString(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	// 256 % 36 != 0, so plain b[i]%len(chars) biases the first few chars.
	// Rejection sampling keeps the distribution uniform.
	var b []byte
	buf := make([]byte, length+length/2+8)
	for len(b) < length {
		if _, err := rand.Read(buf); err != nil {
			// crypto/rand failure must not silently produce a weak
			// all-zeros ("aaaa...") key: fall back to math/rand is not
			// acceptable, so the caller gets a panic-free empty string
			// that fails encryption setup loudly.
			panic("crypto/rand unavailable: " + err.Error())
		}
		for _, v := range buf {
			if int(v) < 252 { // 252 = 7*36, largest multiple of 36 <= 256
				b = append(b, chars[int(v)%len(chars)])
				if len(b) == length {
					break
				}
			}
		}
	}
	return string(b)
}
