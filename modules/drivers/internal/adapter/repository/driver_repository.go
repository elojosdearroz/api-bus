package repository

import (
	"time"

	"github.com/elojosdearroz/api-bus/modules/drivers"
	"github.com/elojosdearroz/api-bus/pkg/uniqueid"
	"gorm.io/gorm"
)

type DriverRepository struct {
	db *gorm.DB
}

func NewDriverRepository(db *gorm.DB)(repo *DriverRepository){
	return &DriverRepository{
		db: db,
	}
}

func(r *DriverRepository) Create(driver *drivers.Driver)(*drivers.Driver, error){
	var err error
	driver.ID, err = uniqueid.GeneratePK("dr")
	if err != nil{
		return nil, err
	}
	now := time.Now()
	driver.CreatedAt = now
	driver.UpdatedAt = now

	res := r.db.Create(driver)
	if res.Error != nil{
		return nil, res.Error
	}
	return driver, nil
}

func(r *DriverRepository) Update(driver *drivers.Driver)(*drivers.Driver, error){
	var driverUpdate drivers.Driver
	driver.UpdatedAt = time.Now()
	res := r.db.Model(&driverUpdate).Where("id=?",driver.ID).Updates(driver)
	if res.RowsAffected == 0{
		return nil, res.Error
	} 
	return driver, nil
}

func(r *DriverRepository) GetAll()([]*drivers.Driver, error){
	var drivers []*drivers.Driver
	res := r.db.Find(&drivers)
	if res.Error != nil{
		return nil, res.Error
	}
	return drivers, nil
}

func(r *DriverRepository) GetByID(id string)(*drivers.Driver, error){
	var driver drivers.Driver
	res := r.db.First(&driver,"id=?",id)
	if res.Error != nil{
		return nil, res.Error
	}
	return &driver, nil
}

func(r *DriverRepository) Delete(id string) error{
	var driverDelete drivers.Driver
	res := r.db.Where("id=?", id).Delete(&driverDelete)
	if res.RowsAffected == 0{
		return res.Error
	}
	return nil
}