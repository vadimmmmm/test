package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var ErrNotOk = errors.New("status not ok")

type ProductService struct {
	httpClient http.Client // используем http.Client, как в app.go
	token      string
	address    string // вида http://host:port
}

func NewProductService(httpClient http.Client, token string, address string) *ProductService {
	return &ProductService{
		httpClient: httpClient,
		token:      token,
		address:    address,
	}
}

// Exists возвращает true, если продукт существует (200 OK от product-service),
// false, nil если 404, и ошибку для прочих статусов/сетевых ошибок.
// На 420/429 повторы делает наш RetryRoundTripper — сюда дойдут только финальные статусы.
func (s *ProductService) Exists(ctx context.Context, sku int64) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/product/%d", s.address, sku),
		http.NoBody,
	)
	if err != nil {
		return false, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}
	req.Header.Add("X-API-KEY", s.token)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("httpClient.Do: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("product-service status %d", resp.StatusCode)
	}
}

// Необязательный метод: может пригодиться, если захочешь читать данные товара.
// Не зависит от пакета model, возвращает локальную структуру.
type GetProductResponse struct {
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Sku   int64  `json:"sku"`
}

func (s *ProductService) GetProductBySku(ctx context.Context, sku int64) (*GetProductResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/product/%d", s.address, sku),
		http.NoBody,
	)
	if err != nil {
		return nil, fmt.Errorf("http.NewRequestWithContext: %w", err)
	}
	req.Header.Add("X-API-KEY", s.token)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("httpClient.Do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("product not found")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product-service status %d", resp.StatusCode)
	}

	var out GetProductResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("json.NewDecoder: %w", err)
	}
	return &out, nil
}
