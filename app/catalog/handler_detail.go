package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
)

type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type ProductDetailResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category Category          `json:"category"`
	Variants []VariantResponse `json:"variants"`
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	if product == nil {
		api.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	productPrice := product.Price.InexactFloat64()

	variants := make([]VariantResponse, len(product.Variants))
	for i, v := range product.Variants {
		price := v.Price.InexactFloat64()
		if v.Price.IsZero() {
			price = productPrice
		}
		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price,
		}
	}

	api.OKResponse(w, ProductDetailResponse{
		Code:  product.Code,
		Price: productPrice,
		Category: Category{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	})
}
