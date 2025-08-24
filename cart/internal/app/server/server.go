package server

import "context"

type CartStore interface {
	Add(userID, skuID int64, count uint32)
	Delete(userID, skuID int64)
	Items(userID int64) map[int64]uint32
}

type Product interface {
	Exists(ctx context.Context, sku int64) (bool, error)
}

type Server struct {
	store   CartStore
	product Product
}

func NewServer(store CartStore, product Product) *Server {
	return &Server{store: store, product: product}
}
