package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryStorage(t *testing.T) {
	storage := NewMemoryStorage()
	assert.NotNil(t, storage)
	value, err := storage.Get("a")
	assert.Equal(t, "", value)
	assert.NoError(t, err)
}

func TestMemoryStorageSet(t *testing.T) {
	storage := NewMemoryStorage()
	assert.NotNil(t, storage)
	err := storage.Set("a", "apple")
	assert.NoError(t, err)
	value, err := storage.Get("a")
	assert.Equal(t, "apple", value)
	assert.NoError(t, err)
}

func TestMemoryStorageDelete(t *testing.T) {
	storage := NewMemoryStorage()
	assert.NotNil(t, storage)
	err := storage.Set("a", "apple")
	assert.NoError(t, err)
	err = storage.Delete("a")
	assert.NoError(t, err)
	value, err := storage.Get("a")
	assert.Equal(t, "", value)
	assert.NoError(t, err)
}
