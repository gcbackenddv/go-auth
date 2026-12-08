package models

import "gorm.io/gorm"

type User struct {
	gorm.Model

	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Phone    string `json:"phone"`
	Password string `json:"-"`

	IsVerified  bool   `json:"is_verified" gorm:"default:false"`
	VerifyToken string `json:"-"`

	IsActive bool `json:"is_active" gorm:"default:true"`

	ResetToken string `json:"-"`
}
