package storage

import (
	"sync"
)

type Storage interface {
	Get(key string) (string error)
	Set(key string, value string) error
	Delete(key string) error
}

type MemoryStorage struct {
	mu    sync.RWMutex
	store map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{store: make(map[string]string)}
}

func (s *MemoryStorage) Get(key string) (string, error) {
	return s.store[key], nil
}

func (s *MemoryStorage) Set(key string, value string) error {
	s.store[key] = value
	return nil
}

func (s *MemoryStorage) Delete(key string) error {
	delete(s.store, key)
	return nil
}
