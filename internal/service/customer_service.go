package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/arkharamadhan/go-mini-pos/internal/entity"
)

type customerService struct {
	customerRepo entity.ICustomerRepository
}

func NewCustomerService(customerRepo entity.ICustomerRepository) entity.ICustomerService {
	return &customerService{
		customerRepo: customerRepo,
	}
} 

func (s *customerService) Create(ctx context.Context, req entity.CreateCustomerRequest) (*entity.CustomerResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	_, err := s.customerRepo.FindByEmail(ctx, email)
	if err == nil {
		return nil, fmt.Errorf("email %s: %w", email, entity.ErrDuplicate)
	}
	if !errors.Is(err, entity.ErrNotFound) {
		return nil, err
	}

	customer := &entity.Customer{
		Name: strings.TrimSpace(req.Name),
		Email: email,
		Phone: strings.TrimSpace(req.Phone),
		Address: strings.TrimSpace(req.Address),
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, err
	}

	res := customer.ToResponse()
	return &res, nil
}

func (s *customerService) FindAll(ctx context.Context) ([]entity.CustomerResponse, error) {
	customers, err := s.customerRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]entity.CustomerResponse, 0, len(customers))
	for i := range customers {
		responses = append(responses, customers[i].ToResponse())
	}

	return responses, nil
}

func (s *customerService) FindByID(ctx context.Context, id uint) (*entity.CustomerResponse, error) {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	res := customer.ToResponse()
	return &res, nil
}

func (s *customerService) Update(ctx context.Context, id uint, req entity.UpdateCustomerRequest) (*entity.CustomerResponse, error) {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email != customer.Email {
		existing, err := s.customerRepo.FindByEmail(ctx, email)
		if err == nil && existing.ID != customer.ID {
			return nil, fmt.Errorf("email %s: %w", email, entity.ErrDuplicate)
		}
		if err != nil && !errors.Is(err, entity.ErrNotFound) {
			return nil, err
		}
	}

	customer.Name = strings.TrimSpace(req.Name)
	customer.Email = email
	customer.Phone = strings.TrimSpace(req.Phone)
	customer.Address = strings.TrimSpace(req.Address)

	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return nil, err
	}

	res := customer.ToResponse()
	return &res, nil
}

func (s *customerService) Delete(ctx context.Context, id uint) error {
	return s.customerRepo.Delete(ctx, id)
}