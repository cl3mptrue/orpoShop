package entities

import "time"

const (
	ProductStatusActive   = "active"
	ProductStatusInactive = "inactive"
)

// Product соответствует сущности "ТОВАР": артикул (PK), название, описание, категория, статус, на складе.
type Product struct {
	SKU         string `gorm:"column:sku;primaryKey" json:"sku"`
	Name        string `gorm:"column:name;not null" json:"name"`
	Description string `gorm:"column:description" json:"description"`
	Category    string `gorm:"column:category" json:"category"`
	Status      string    `gorm:"column:status;not null;default:active" json:"status"`
	InStock     int       `gorm:"column:in_stock;not null;default:0" json:"in_stock"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
