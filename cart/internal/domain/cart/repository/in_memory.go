package repository

import (
	product_service "route256/cart/internal/domain/products/service"
	"sync"
)

type Product struct {
	ProductInfo *product_service.GetProductResponse
	Count       uint32
}

type Store struct {
	mx   sync.RWMutex
	data map[int64]map[int64]*Product // user -> sku -> count
}

func NewInMemoryStore() *Store {
	return &Store{data: make(map[int64]map[int64]*Product)}
}

func (s *Store) Add(userID, skuID int64, count uint32, product *product_service.GetProductResponse) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if s.data[userID] == nil {
		s.data[userID] = make(map[int64]*Product)
	}
	_, ok := s.data[userID][skuID]
	if !ok {
		s.data[userID][skuID] = &Product{ProductInfo: product, Count: count}
		return
	}
	s.data[userID][skuID].Count += count

}

func (s *Store) Delete(userID, skuID int64) {
	s.mx.Lock()
	defer s.mx.Unlock()
	if s.data[userID] == nil {
		return
	}
	delete(s.data[userID], skuID)
}

func (s *Store) Items(userID int64) map[int64]*Product {
	s.mx.RLock()
	defer s.mx.RUnlock()
	if _, ok := s.data[userID]; !ok {
		return nil
	}
	return s.data[userID]
}
