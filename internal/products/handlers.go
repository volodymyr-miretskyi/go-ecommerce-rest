package products

import (
	"encoding/json"
	"log"
	"net/http"

	repo "github.com/volodymyr-miretskyi/go-ecom/internal/adapters/postgresql/sqlc"
	JSON "github.com/volodymyr-miretskyi/go-ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	JSON.Write(w, http.StatusOK, products)
}

func (h *handler) AddProduct(w http.ResponseWriter, r *http.Request) {
	var args repo.AddProductParams

	encode_err := json.NewDecoder(r.Body).Decode(&args)
	if encode_err != nil {
		http.Error(w, encode_err.Error(), http.StatusBadRequest)
	}
	defer r.Body.Close()

	product_id, err := h.service.AddProduct(r.Context(), args)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	JSON.Write(w, http.StatusCreated, product_id)
}
