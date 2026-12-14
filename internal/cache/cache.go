package cache

import (
	"errors"
	"sync"
	"time"

	"github.com/ArjitGopher/distributed-cache/internal/hashring"
)

var ErrNotFound = errors.New("cache entry not found")

type Entry struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Node      string    `json:"node"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Store struct {
	mu   sync.RWMutex
	data map[string]Entry
	ring *hashring.Ring
}

func New(nodes []string, replicas int) *Store {
	ring := hashring.New(replicas)
	for _, node := range nodes {
		ring.AddNode(node)
	}

	return &Store{
		data: make(map[string]Entry),
		ring: ring,
	}
}

func (s *Store) Put(key, value string) (Entry, bool) {
	node, ok := s.ring.GetNode(key)
	if !ok {
		return Entry{}, false
	}

	entry := Entry{
		Key:       key,
		Value:     value,
		Node:      node,
		UpdatedAt: time.Now().UTC(),
	}

	s.mu.Lock()
	s.data[key] = entry
	s.mu.Unlock()

	return entry, true
}

func (s *Store) Get(key string) (Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok {
		return Entry{}, ErrNotFound
	}

	return entry, nil
}

func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; !ok {
		return ErrNotFound
	}

	delete(s.data, key)
	return nil
}

func (s *Store) Nodes() []string {
	return s.ring.Nodes()
}
