package dto

import (
	"time"

	"github.com/elojosdearroz/api-bus/modules/drivers"
)

type DriverResponse struct {
	ID 			  string `json:"id"`
	BusID         int `json:"bus_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	LicenseNumber string `json:"license_number"`
	Email         string `json:"email"`
	Phone         int `json:"phone"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updateAt"`
}

func FromDriveToResponse(driver *drivers.Driver) DriverResponse{
	return DriverResponse{
		ID: driver.ID,
		BusID: driver.BusID,
		FirstName: driver.FirstName,
		LastName: driver.LastName,
		LicenseNumber: driver.LicenseNumber,
		Email: driver.Email,
		Phone: driver.Phone,
		CreatedAt: driver.CreatedAt,
		UpdatedAt: driver.UpdatedAt,
	}
}

func FromDriveListToResponse(drivers []*drivers.Driver) []DriverResponse{
	response := make([]DriverResponse, len(drivers))
	for i, driver := range drivers{
		response[i] = FromDriveToResponse(driver)
	}
	return response
}