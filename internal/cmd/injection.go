package cmd

import (
	"github.com/arkharamadhan/go-mini-pos/internal/entity"
	"github.com/arkharamadhan/go-mini-pos/internal/repository"
	"github.com/arkharamadhan/go-mini-pos/internal/service"
	"gorm.io/gorm"
)

func InitCustomerService(db *gorm.DB) entity.ICustomerService {
	customerRepo := repository.NewCustomerRepository(db)
	return service.NewCustomerService(customerRepo)
}