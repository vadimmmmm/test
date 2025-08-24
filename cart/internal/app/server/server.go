package server

import (
	"context"
	cart_repo "route256/cart/internal/domain/cart/repository"
	product_service "route256/cart/internal/domain/products/service"
)

type CartStore interface {
	Add(userID, skuID int64, count uint32, product *product_service.GetProductResponse)
	Delete(userID, skuID int64)
	Items(userID int64) map[int64]*cart_repo.Product
}

type Product interface {
	GetProductBySku(ctx context.Context, sku int64) (*product_service.GetProductResponse, error)
}

type Server struct {
	store   CartStore
	product Product
}

func NewServer(store CartStore, product Product) *Server {
	return &Server{store: store, product: product}
}
