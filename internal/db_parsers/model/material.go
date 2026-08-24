package model

type IronMaterial struct {
	ID     uint   `gorm:"primaryKey"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

type AllMaterial struct {
	ID     uint   `gorm:"primaryKey"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}
