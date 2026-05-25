package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	listProducts    func(f models.ProductFilter) ([]models.Product, int64, error)
	getProductByCode func(code string) (*models.Product, error)
}

func (m *mockRepo) ListProducts(f models.ProductFilter) ([]models.Product, int64, error) {
	return m.listProducts(f)
}

func (m *mockRepo) GetProductByCode(code string) (*models.Product, error) {
	return m.getProductByCode(code)
}

func TestHandleGetByCode(t *testing.T) {
	clothingCategory := models.Category{Code: "clothing", Name: "Clothing"}

	variantPrice := decimal.NewFromFloat(11.99)
	productPrice := decimal.NewFromFloat(10.99)

	fullProduct := &models.Product{
		Code:     "PROD001",
		Price:    productPrice,
		Category: clothingCategory,
		Variants: []models.Variant{
			{Name: "Variant A", SKU: "SKU001A", Price: variantPrice},
			{Name: "Variant B", SKU: "SKU001B", Price: decimal.Zero},
		},
	}

	t.Run("product found returns 200 with category and variants", func(t *testing.T) {
		repo := &mockRepo{
			getProductByCode: func(code string) (*models.Product, error) {
				return fullProduct, nil
			},
		}
		handler := NewCatalogHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp ProductDetailResponse
		assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, "PROD001", resp.Code)
		assert.Equal(t, 10.99, resp.Price)
		assert.Equal(t, "clothing", resp.Category.Code)
		assert.Equal(t, "Clothing", resp.Category.Name)
		assert.Len(t, resp.Variants, 2)
	})

	t.Run("variant without price inherits product price", func(t *testing.T) {
		repo := &mockRepo{
			getProductByCode: func(code string) (*models.Product, error) {
				return fullProduct, nil
			},
		}
		handler := NewCatalogHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		var resp ProductDetailResponse
		json.Unmarshal(rec.Body.Bytes(), &resp)

		assert.Equal(t, 11.99, resp.Variants[0].Price)
		assert.Equal(t, 10.99, resp.Variants[1].Price)
	})

	t.Run("product not found returns 404", func(t *testing.T) {
		repo := &mockRepo{
			getProductByCode: func(code string) (*models.Product, error) {
				return nil, nil
			},
		}
		handler := NewCatalogHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/catalog/INEXISTENTE", nil)
		req.SetPathValue("code", "INEXISTENTE")
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		repo := &mockRepo{
			getProductByCode: func(code string) (*models.Product, error) {
				return nil, errors.New("db connection failed")
			},
		}
		handler := NewCatalogHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()

		handler.HandleGetByCode(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
