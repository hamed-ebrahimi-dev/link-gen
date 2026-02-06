package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Username  string         `json:"username" gorm:"column:username;uniqueIndex;not null;size:32" validate:"required,min=3,max=32"`
	Password  string         `json:"-" gorm:"column:password;not null;size:255" validate:"required,min=8,max=128"`
	CreatedAt time.Time      `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;index"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	return nil
}

func (u *User) BeforeUpdate(tx *gorm.DB) error {
	return nil
}
