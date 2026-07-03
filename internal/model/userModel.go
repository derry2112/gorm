package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name   string `gorm:"type:varchar(100);not null"`
	Email  string `gorm:"type:varchar(100);uniqueIndex;not null"`
	RoleID uint
	Role   Role
}

type Role struct {
	gorm.Model
	RoleName string `gorm:"type:varchar(50);uniqueIndex;not null"`
	Users    []User
}
