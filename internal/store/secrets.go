package store

import (
	"errors"
	"sync"

	"github.com/egoist/mygo"
)

const SpeechSecretKey = "__speech__"

// SecretStore encrypts API keys via the OS credential store.
// Plaintext keys are never written to JSON files or logs.
type SecretStore interface {
	Set(key, plain string) error
	Get(key string) (string, error)
	Has(key string) bool
	Remove(key string) error
}

// OSSecretStore backs SecretStore with mygo.Secrets (Windows Credential Manager,
// macOS Keychain, Linux Secret Service).
type OSSecretStore struct {
	service string
}

func NewOSSecretStore(service string) *OSSecretStore {
	return &OSSecretStore{service: service}
}

func (o *OSSecretStore) mod() mygo.SecretsModule {
	if o.service != "" {
		return mygo.Secrets.Service(o.service)
	}
	return mygo.Secrets
}

func (o *OSSecretStore) Set(key, plain string) error {
	if plain == "" {
		return o.Remove(key)
	}
	return o.mod().Set(key, []byte(plain))
}

func (o *OSSecretStore) Get(key string) (string, error) {
	b, err := o.mod().Get(key)
	if err != nil {
		if errors.Is(err, mygo.ErrSecretNotFound) {
			return "", nil
		}
		return "", err
	}
	return string(b), nil
}

func (o *OSSecretStore) Has(key string) bool {
	v, err := o.Get(key)
	return err == nil && v != ""
}

func (o *OSSecretStore) Remove(key string) error {
	err := o.mod().Delete(key)
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return nil
	}
	return err
}

// MemorySecretStore is an in-memory SecretStore used by automated tests.
type MemorySecretStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemorySecretStore() *MemorySecretStore {
	return &MemorySecretStore{data: make(map[string]string)}
}

func (m *MemorySecretStore) Set(key, plain string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if plain == "" {
		delete(m.data, key)
		return nil
	}
	m.data[key] = plain
	return nil
}

func (m *MemorySecretStore) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[key], nil
}

func (m *MemorySecretStore) Has(key string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[key] != ""
}

func (m *MemorySecretStore) Remove(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}
