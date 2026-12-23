package storage

import (
	"bytes"
	"context"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ktarila/go-web-boilerplate/internal/domain"
)

// Memory is a Store held in memory, for tests.
type Memory struct {
	mu    sync.Mutex
	files map[string]memoryFile
}

type memoryFile struct {
	data  []byte
	saved time.Time
}

// NewMemory is an empty store.
func NewMemory() *Memory { return &Memory{files: map[string]memoryFile{}} }

func (m *Memory) Put(_ context.Context, key, _ string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[key] = memoryFile{b, time.Now()}
	return nil
}

func (m *Memory) Get(_ context.Context, key string) (io.ReadCloser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.files[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(f.data)), nil
}

func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, key)
	return nil
}

func (m *Memory) List(_ context.Context, prefix string, fn func(Object) error) error {
	m.mu.Lock()
	var all []Object
	for k, f := range m.files {
		if strings.HasPrefix(k, prefix) {
			all = append(all, Object{k, int64(len(f.data)), f.saved})
		}
	}
	m.mu.Unlock()
	sort.Slice(all, func(i, j int) bool { return all[i].Key < all[j].Key })
	for _, o := range all {
		if err := fn(o); err != nil {
			return err
		}
	}
	return nil
}

// Age makes a file look saved that long ago, for testing the sweep.
func (m *Memory) Age(key string, by time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if f, ok := m.files[key]; ok {
		f.saved = f.saved.Add(-by)
		m.files[key] = f
	}
}
