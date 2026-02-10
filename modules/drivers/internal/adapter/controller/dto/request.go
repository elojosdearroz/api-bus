package dto

import "github.com/elojosdearroz/api-bus/modules/drivers"

type RegisterDriverRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	LicenseNumber string `json:"lisence_number" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8"`
	Phone 	  int `json:"phone" binding:"required"`
}

func (r *RegisterDriverRequest) ToDriver() drivers.Driver {
	return drivers.Driver{
		FirstName: r.FirstName,
		LastName:  r.LastName,
		LicenseNumber: r.LicenseNumber,
		Email:     r.Email,
		Password:  r.Password,
		Phone: r.Phone,
	}
}

type UpdateDriverRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone 	  int `json:"phone"`
}

func (r *UpdateDriverRequest) ToDriver(id string) drivers.Driver {
	return drivers.Driver{
		ID:        id,
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Phone: r.Phone,
	}
}