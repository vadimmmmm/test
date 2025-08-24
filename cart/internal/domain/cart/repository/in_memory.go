package repository

import "sync"

type Store struct {
	mx   sync.RWMutex
	data map[int64]map[int64]uint32 // user -> sku -> count
}

func NewInMemoryStore() *Store {
	return &Store{data: make(map[int64]map[int64]uint32)}
}

func (s *Store) Add(userID, skuID int64, count uint32) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if s.data[userID] == nil {
		s.data[userID] = make(map[int64]uint32)
	}
	s.data[userID][skuID] += count
}

func (s *Store) Delete(userID, skuID int64) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if s.data[userID] == nil {
		return
	}
	delete(s.data[userID], skuID)
}

// ВАЖНО: именно такая сигнатура
func (s *Store) Items(userID int64) map[int64]uint32 {
	s.mx.RLock()
	defer s.mx.RUnlock()

	out := make(map[int64]uint32)
	if m := s.data[userID]; m != nil {
		for sku, cnt := range m {
			out[sku] = cnt
		}
	}
	return out
}
