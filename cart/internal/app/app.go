package app

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"route256/cart/internal/app/server"
	cartrepo "route256/cart/internal/domain/cart/repository"
	product_service "route256/cart/internal/domain/products/service"
	"route256/cart/internal/infra/config"
	"route256/cart/internal/infra/http/middlewares"
	"route256/cart/internal/infra/http/round_trippers"
)

type App struct {
	config *config.Config
	server http.Server
}

func NewApp(configPath string) (*App, error) {
	c, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("config.LoadConfig: %w", err)
	}

	a := &App{config: c}
	a.server.ReadTimeout = 10 * time.Second
	a.server.WriteTimeout = 10 * time.Second
	a.server.IdleTimeout = 60 * time.Second
	a.server.Handler = a.bootstrapHandlers()

	return a, nil
}

func (a *App) ListenAndServe() error {
	addr := fmt.Sprintf("%s:%d", a.config.Service.Host, a.config.Service.Port)

	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	fmt.Println("cart-service bootstrap on", addr)
	return a.server.Serve(l)
}

func (a *App) bootstrapHandlers() http.Handler {
	// HTTP-клиент: логирование + ретраи (420/429)
	tr := http.DefaultTransport
	tr = round_trippers.NewLogRoundTripper(tr)
	tr = round_trippers.NewRetryRoundTripper(tr, 3, 150*time.Millisecond)

	httpClient := http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	// Базовый адрес product-service с префиксом схемы
	base := a.config.ProductService.Host
	if !strings.HasPrefix(strings.ToLower(base), "http") {
		base = "http://" + base
	}

	productSvc := product_service.NewProductService(
		httpClient,
		a.config.ProductService.Token,
		fmt.Sprintf("%s:%d", base, a.config.ProductService.Port),
	)

	// In-memory хранилище корзины
	store := cartrepo.NewInMemoryStore()

	// HTTP-сервер c зависимостями
	s := server.NewServer(store, productSvc)

	mux := http.NewServeMux()
	// health
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// просмотр корзины пользователя (для демонстрации)
	mux.HandleFunc("GET /user/{user}/cart", s.GetCartHandler)

	// контракт по ДЗ
	mux.HandleFunc("POST /user/{user}/cart/{sku}", s.AddToCartHandler)
	mux.HandleFunc("DELETE /user/{user}/cart/{sku}", s.DeleteFromCartHandler)

	return middlewares.NewTimerMiddleware(mux)
}
