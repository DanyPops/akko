package broker

import "sync"

// StateStore is a thread-safe cache of the last-emitted JSON per operator.
// The broker updates it on every EmitFunc call; GetState() reads from it.
type StateStore struct {
	mu   sync.RWMutex
	data map[string]string // operator name → last JSON
}

func NewStateStore() *StateStore {
	return &StateStore{data: make(map[string]string)}
}

func (s *StateStore) Set(name, json string) {
	s.mu.Lock()
	s.data[name] = json
	s.mu.Unlock()
}

func (s *StateStore) Get(name string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[name]
}
