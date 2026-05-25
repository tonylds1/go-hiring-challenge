package catalog

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type ProductRepository interface {
	ListProducts(f models.ProductFilter) ([]models.Product, int64, error)
	GetProductByCode(code string) (*models.Product, error)
}

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Product struct {
	Code     string   `json:"code"`
	Price    float64  `json:"price"`
	Category Category `json:"category"`
}

type Response struct {
	Products []Product `json:"products"`
	Total    int64     `json:"total"`
}

type CatalogHandler struct {
	repo ProductRepository
}

func NewCatalogHandler(r ProductRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	offset, err := parseIntParam(q.Get("offset"), 0)
	if err != nil || offset < 0 {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid offset")
		return
	}

	limit, err := parseIntParam(q.Get("limit"), 10)
	if err != nil || limit < 1 {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid limit")
		return
	}
	if limit > 100 {
		limit = 100
	}

	filter := models.ProductFilter{
		CategoryCode: q.Get("category"),
		Offset:       offset,
		Limit:        limit,
	}

	if priceLt := q.Get("price_lt"); priceLt != "" {
		d, err := decimal.NewFromString(priceLt)
		if err != nil {
			api.ErrorResponse(w, http.StatusBadRequest, "invalid price_lt")
			return
		}
		filter.PriceLessThan = &d
	}

	res, total, err := h.repo.ListProducts(filter)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: Category{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		}
	}

	api.OKResponse(w, Response{Products: products, Total: total})
}

func parseIntParam(s string, defaultVal int) (int, error) {
	if s == "" {
		return defaultVal, nil
	}
	return strconv.Atoi(s)
}
