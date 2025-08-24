package main

import (
	"log"
	"os"

	"route256/cart/internal/app"
)

func main() {
	cfg := os.Getenv("CART_CONFIG")
	if cfg == "" {
		cfg = "configs/values_local.yaml"
	}

	a, err := app.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := a.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
