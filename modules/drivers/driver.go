package drivers

import (
	"time"

	"gorm.io/gorm"
)

type Driver struct {
	ID            string
	BusID		  int
	FirstName     string
	LastName      string
	LicenseNumber string
	Email         string
	Password      string
	Phone		  int
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

type IDriverService interface{
	GetAll() (result []*Driver, err error)
	Register(student *Driver) (*Driver, error)
	GetByID(id string) (*Driver, error)
	Update(student *Driver) (*Driver, error)
	Delete(id string) error
}