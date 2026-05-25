package categories

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	getAllCategories func() ([]models.Category, error)
	createCategory   func(c *models.Category) error
}

func (m *mockRepo) GetAllCategories() ([]models.Category, error) {
	return m.getAllCategories()
}

func (m *mockRepo) CreateCategory(c *models.Category) error {
	return m.createCategory(c)
}

var seedCategories = []models.Category{
	{Code: "clothing", Name: "Clothing"},
	{Code: "shoes", Name: "Shoes"},
	{Code: "accessories", Name: "Accessories"},
}

func TestHandleList(t *testing.T) {
	t.Run("success returns 200 with categories", func(t *testing.T) {
		repo := &mockRepo{
			getAllCategories: func() ([]models.Category, error) {
				return seedCategories, nil
			},
		}
		handler := NewCategoriesHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp []models.Category
		assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Len(t, resp, 3)
		assert.Equal(t, "clothing", resp[0].Code)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		repo := &mockRepo{
			getAllCategories: func() ([]models.Category, error) {
				return nil, errors.New("db error")
			},
		}
		handler := NewCategoriesHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()

		handler.HandleList(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestHandleCreate(t *testing.T) {
	t.Run("valid body returns 201 with created category", func(t *testing.T) {
		repo := &mockRepo{
			createCategory: func(c *models.Category) error {
				return nil
			},
		}
		handler := NewCategoriesHandler(repo)

		body, _ := json.Marshal(map[string]string{"code": "new", "name": "New"})
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.HandleCreate(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp models.Category
		assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, "new", resp.Code)
		assert.Equal(t, "New", resp.Name)
	})

	t.Run("malformed JSON returns 400", func(t *testing.T) {
		repo := &mockRepo{}
		handler := NewCategoriesHandler(repo)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader([]byte("not-json")))
		rec := httptest.NewRecorder()

		handler.HandleCreate(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("empty fields returns 400", func(t *testing.T) {
		repo := &mockRepo{}
		handler := NewCategoriesHandler(repo)

		body, _ := json.Marshal(map[string]string{"code": "", "name": ""})
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.HandleCreate(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		repo := &mockRepo{
			createCategory: func(c *models.Category) error {
				return errors.New("duplicate key")
			},
		}
		handler := NewCategoriesHandler(repo)

		body, _ := json.Marshal(map[string]string{"code": "clothing", "name": "Clothing"})
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
		rec := httptest.NewRecorder()

		handler.HandleCreate(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
