package injection

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
)

// Payload holds the values baked into the agent binary at build time.
type Payload struct {
	ControlChannelName  string `json:"c_name"`
	ControlChannelToken string `json:"c_tok"`
	BranchPath          string `json:"b_path"`
	CloudStorageName    string `json:"s_name"`
	CloudStorageToken   string `json:"s_tok"`
	EncryptionKeysJSON  string `json:"keys"`
}

func xor(data, key []byte) []byte {
	out := make([]byte, len(data))
	for i := range data {
		out[i] = data[i] ^ key[i%len(key)]
	}
	return out
}

// Seal serializes and obfuscates the payload, returning the base64-encoded
// ciphertext and the base64-encoded random key to be passed via ldflags.
func Seal(p *Payload) (encB64 string, keyB64 string, err error) {
	if p == nil {
		return "", "", errors.New("nil payload")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return "", "", err
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return "", "", err
	}

	enc := xor(data, key)
	return base64.StdEncoding.EncodeToString(enc), base64.StdEncoding.EncodeToString(key), nil
}

// Unseal decodes and decrypts the payload from the two base64-encoded strings.
func Unseal(encB64, keyB64 string) (*Payload, error) {
	if encB64 == "" || keyB64 == "" {
		return nil, errors.New("empty sealed payload")
	}
	enc, err := base64.StdEncoding.DecodeString(encB64)
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil {
		return nil, err
	}
	if len(key) == 0 {
		return nil, errors.New("empty decryption key")
	}

	data := xor(enc, key)
	var p Payload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
