package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type Entry struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
	Note     string `json:"note"`
}

type Store struct {
	path  string
	key   []byte
	items []Entry
}

func Load(path, masterKey string) (*Store, error) {
	s := &Store{path: path}
	s.key = deriveKey(masterKey)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	plain, err := decrypt(data, s.key)
	if err != nil {
		return nil, err
	}
	if len(plain) == 0 {
		return s, nil
	}
	return s, json.Unmarshal(plain, &s.items)
}

func (s *Store) Save() error {
	plain, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	enc, err := encrypt(plain, s.key)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, enc, 0o644)
}

func (s *Store) Add(name, username, password, note string) {
	s.items = append(s.items, Entry{
		Name:     name,
		Username: username,
		Password: password,
		Note:     note,
	})
}

func (s *Store) Get(name string) (Entry, bool) {
	for _, e := range s.items {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

func (s *Store) List() []string {
	names := make([]string, len(s.items))
	for i, e := range s.items {
		names[i] = e.Name
	}
	return names
}

func (s *Store) Delete(name string) bool {
	for i, e := range s.items {
		if e.Name == name {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true
		}
	}
	return false
}

func deriveKey(master string) []byte {
	h := sha256.Sum256([]byte(master))
	return h[:]
}

func encrypt(plain []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return aesGCM.Seal(nonce, nonce, plain, nil), nil
}

func decrypt(ciphertext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("密文太短")
	}
	nonce, enc := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return aesGCM.Open(nil, nonce, enc, nil)
}

var _ = fmt.Println
