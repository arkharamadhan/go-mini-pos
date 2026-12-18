package entity

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"type:varchar(150);not null"`
	Email     string `gorm:"type:varchar(150);uniqueIndex;not null"`
	Phone     string `gorm:"type:varchar(30)"`
	Address   string `gorm:"type:text"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (Customer) TableName() string {
	return "customers"
}

type CreateCustomerRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=150"`
	Email   string `json:"email" binding:"required,email,max=150"`
	Phone   string `json:"phone" binding:"omitempty,max=30"`
	Address string `json:"address" binding:"omitempty"`
}

type UpdateCustomerRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=150"`
	Email   string `json:"email" binding:"required,email,max=150"`
	Phone   string `json:"phone" binding:"omitempty,max=30"`
	Address string `json:"address" binding:"omitempty"`
}

type CustomerResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Customer) ToResponse() CustomerResponse {
	return CustomerResponse{
		ID:        c.ID,
		Name:      c.Name,
		Email:     c.Email,
		Phone:     c.Phone,
		Address:   c.Address,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

type ICustomerRepository interface {
	Create(ctx context.Context, customer *Customer) error
	FindAll(ctx context.Context) ([]Customer, error)
	FindByID(ctx context.Context, id uint) (*Customer, error)
	FindByEmail(ctx context.Context, email string) (*Customer, error)
	Update(ctx context.Context, customer *Customer) error
	Delete(ctx context.Context, id uint) error
}

type ICustomerService interface {
	Create(ctx context.Context, req CreateCustomerRequest) (*CustomerResponse, error)
	FindAll(ctx context.Context) ([]CustomerResponse, error)
	FindByID(ctx context.Context, id uint) (*CustomerResponse, error)
	Update(ctx context.Context, id uint, req UpdateCustomerRequest) (*CustomerResponse, error)
	Delete(ctx context.Context, id uint) error
}
