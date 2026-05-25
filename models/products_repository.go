package models

import (
	"errors"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductFilter struct {
	CategoryCode  string
	PriceLessThan *decimal.Decimal
	Offset        int
	Limit         int
}

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) ListProducts(f ProductFilter) ([]Product, int64, error) {
	query := r.db.Model(&Product{})

	if f.CategoryCode != "" {
		query = query.Where("category_id = (SELECT id FROM product_categories WHERE code = ?)", f.CategoryCode)
	}

	if f.PriceLessThan != nil {
		query = query.Where("price < ?", f.PriceLessThan)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []Product
	if err := query.Preload("Category").Preload("Variants").
		Offset(f.Offset).Limit(f.Limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	err := r.db.Preload("Category").Preload("Variants").
		Where("code = ?", code).First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &product, nil
}
