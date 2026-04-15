package user

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleUser  Role = "USER"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Email     string         `gorm:"uniqueIndex;not null;size:255" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	FirstName string         `gorm:"size:100" json:"first_name"`
	LastName  string         `gorm:"size:100" json:"last_name"`
	Phone     string         `gorm:"size:20" json:"phone"`
	Role      Role           `gorm:"type:varchar(20);default:USER" json:"role"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	Addresses []Address      `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Address struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	Title       string    `gorm:"size:100;not null" json:"title"`
	FullAddress string    `gorm:"type:text;not null" json:"full_address"`
	City        string    `gorm:"size:100" json:"city"`
	District    string    `gorm:"size:100" json:"district"`
	ZipCode     string    `gorm:"size:10" json:"zip_code"`
	Phone       string    `gorm:"size:20" json:"phone"`
	IsDefault   bool      `gorm:"default:false" json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
