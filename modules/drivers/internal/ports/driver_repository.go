package ports

import "github.com/elojosdearroz/api-bus/modules/drivers"

type IDriverRepository interface {
	Create(driver *drivers.Driver)(*drivers.Driver, error)
	Update(driver *drivers.Driver)(*drivers.Driver, error)
	GetAll()([]*drivers.Driver, error)
	GetByID(id string)(*drivers.Driver, error)
	Delete(id string) error
}