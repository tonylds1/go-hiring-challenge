package models

type Category struct {
	ID   uint   `gorm:"primaryKey" json:"-"`
	Code string `gorm:"uniqueIndex;not null" json:"code"`
	Name string `gorm:"not null" json:"name"`
}

func (c *Category) TableName() string {
	return "product_categories"
}
