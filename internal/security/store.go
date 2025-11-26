package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"os"
)

type Credentials struct {
	Provider string `json:"provider"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Store struct {
	filename string
	masterKey []byte
}

func NewStore(filename string, masterKey []byte) *Store {
	return &Store{filename: filename, masterKey: masterKey}
}

func (s *Store) Save(creds []Credentials) error {
	data, err := json.Marshal(creds)
	if err != nil { return err }
	enc, err := aesGCMEncrypt(data, s.masterKey)
	if err != nil { return err }
	return os.WriteFile(s.filename, enc, 0600)
}

func (s *Store) Load() ([]Credentials, error) {
	enc, err := os.ReadFile(s.filename)
	if err != nil { return nil, err }
	plain, err := aesGCMDecrypt(enc, s.masterKey)
	if err != nil { return nil, err }
	var creds []Credentials
	if err := json.Unmarshal(plain, &creds); err != nil { return nil, err }
	return creds, nil
}

func aesGCMEncrypt(plain, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil { return nil, err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return nil, err }
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil { return nil, err }
	return append(nonce, gcm.Seal(nil, nonce, plain, nil)...), nil
}

func aesGCMDecrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil { return nil, err }
	gcm, err := cipher.NewGCM(block)
	if err != nil { return nil, err }
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("cipher too short")
	}
	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ct, nil)
}
