package service

import (
	"github.com/elojosdearroz/api-bus/modules/drivers"
	"github.com/elojosdearroz/api-bus/modules/drivers/internal/ports"
)

type DriverService struct {
	repo ports.IDriverRepository
}

func NewDriverService(repo ports.IDriverRepository)(service *DriverService){
	return &DriverService{
		repo: repo,
	}
}

func(s *DriverService) Register(driver *drivers.Driver)(*drivers.Driver, error){
	return s.repo.Create(driver)
}

func(s *DriverService) Update(driver *drivers.Driver)(*drivers.Driver, error){
	return s.repo.Update(driver)
}

func(s *DriverService) GetAll()([]*drivers.Driver, error){
	return s.repo.GetAll()
}

func(s *DriverService) GetByID(id string)(*drivers.Driver, error){
	return s.repo.GetByID(id)
}

func(s *DriverService) Delete(id string) error{
	return s.repo.Delete(id)
}