package model

import "gorm.io/gorm"

type Order struct {
	ID     string `gorm:"primaryKey"`
	Amount int
	Note   *string // nil → NULL di PostgreSQL
	gorm.Model
}
