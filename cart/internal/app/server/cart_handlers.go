package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type addBody struct {
	Count uint32 `json:"count"`
}

// POST /user/{user}/cart/{sku}
func (s *Server) AddToCartHandler(w http.ResponseWriter, r *http.Request) {
	userStr := r.PathValue("user")
	skuStr := r.PathValue("sku")

	userID, err1 := strconv.ParseInt(userStr, 10, 64)
	skuID, err2 := strconv.ParseInt(skuStr, 10, 64)
	if err1 != nil || err2 != nil || userID <= 0 || skuID <= 0 {
		MakeErrorResponse(w, errors.New("user_id and sku_id must be positive integers"), http.StatusBadRequest)
		return
	}

	var body addBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		MakeErrorResponse(w, errors.New("invalid json body"), http.StatusBadRequest)
		return
	}
	if body.Count == 0 {
		MakeErrorResponse(w, errors.New("count must be > 0"), http.StatusBadRequest)
		return
	}

	ok, err := s.product.Exists(r.Context(), skuID)
	if err != nil {
		MakeErrorResponse(w, errors.New("product-service error"), http.StatusBadGateway)
		return
	}
	if !ok {
		MakeErrorResponse(w, errors.New("sku not found"), http.StatusNotFound)
		return
	}

	s.store.Add(userID, skuID, body.Count)
	w.WriteHeader(http.StatusOK)
}

// DELETE /user/{user}/cart/{sku}
func (s *Server) DeleteFromCartHandler(w http.ResponseWriter, r *http.Request) {
	userStr := r.PathValue("user")
	skuStr := r.PathValue("sku")

	userID, err1 := strconv.ParseInt(userStr, 10, 64)
	skuID, err2 := strconv.ParseInt(skuStr, 10, 64)
	if err1 != nil || err2 != nil || userID <= 0 || skuID <= 0 {
		MakeErrorResponse(w, errors.New("user_id and sku_id must be positive integers"), http.StatusBadRequest)
		return
	}

	s.store.Delete(userID, skuID)
	w.WriteHeader(http.StatusOK)
}

// GET /user/{user}/cart
func (s *Server) GetCartHandler(w http.ResponseWriter, r *http.Request) {
	userStr := r.PathValue("user")
	userID, err := strconv.ParseInt(userStr, 10, 64)
	if err != nil || userID <= 0 {
		MakeErrorResponse(w, errors.New("user_id must be positive integer"), http.StatusBadRequest)
		return
	}

	type item struct {
		Sku   int64  `json:"sku"`
		Count uint32 `json:"count"`
	}
	type resp struct {
		Items []item `json:"items"`
	}

	raw := s.store.Items(userID)
	out := make([]item, 0, len(raw))
	for sku, cnt := range raw {
		out = append(out, item{Sku: sku, Count: cnt})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp{Items: out})
}
