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
	listProducts     func(f models.ProductFilter) ([]models.Product, int64, error)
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

func TestHandleGet(t *testing.T) {
	clothingCategory := models.Category{Code: "clothing", Name: "Clothing"}

	sampleProducts := []models.Product{
		{
			Code:     "PROD001",
			Price:    decimal.NewFromFloat(10.99),
			Category: clothingCategory,
		},
	}

	t.Run("empty list returns 200 with empty products and total 0", func(t *testing.T) {
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				return []models.Product{}, 0, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp Response
		assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Empty(t, resp.Products)
		assert.Equal(t, int64(0), resp.Total)
	})

	t.Run("list with products returns 200 with code, price and category", func(t *testing.T) {
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				return sampleProducts, 1, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp Response
		assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Len(t, resp.Products, 1)
		assert.Equal(t, "PROD001", resp.Products[0].Code)
		assert.Equal(t, 10.99, resp.Products[0].Price)
		assert.Equal(t, "clothing", resp.Products[0].Category.Code)
		assert.Equal(t, int64(1), resp.Total)
	})

	t.Run("pagination params are propagated to repository", func(t *testing.T) {
		var captured models.ProductFilter
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				captured = f
				return []models.Product{}, 0, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=5&limit=20", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 5, captured.Offset)
		assert.Equal(t, 20, captured.Limit)
	})

	t.Run("limit above 100 is capped to 100", func(t *testing.T) {
		var captured models.ProductFilter
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				captured = f
				return []models.Product{}, 0, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=200", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 100, captured.Limit)
	})

	t.Run("limit 0 returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(&mockRepo{}).HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("negative limit returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=-1", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(&mockRepo{}).HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("negative offset returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=-1", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(&mockRepo{}).HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("category filter is propagated to repository", func(t *testing.T) {
		var captured models.ProductFilter
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				captured = f
				return []models.Product{}, 0, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog?category=clothing", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "clothing", captured.CategoryCode)
	})

	t.Run("price_lt filter is propagated to repository", func(t *testing.T) {
		var captured models.ProductFilter
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				captured = f
				return []models.Product{}, 0, nil
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog?price_lt=15.00", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.NotNil(t, captured.PriceLessThan)
		assert.Equal(t, "15", captured.PriceLessThan.String())
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		repo := &mockRepo{
			listProducts: func(f models.ProductFilter) ([]models.Product, int64, error) {
				return nil, 0, errors.New("db error")
			},
		}
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewCatalogHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
