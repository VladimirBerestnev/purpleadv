package models

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	UserId   uint      `json:"user_id"`
	Products []Product `gorm:"many2many:order_products"`
}
