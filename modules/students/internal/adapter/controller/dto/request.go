package dto

import (
	"time"

	"github.com/elojosdearroz/api-bus/modules/students"
)

type RegisterStudentRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8"`
	Adress    string `json:"address"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (r *RegisterStudentRequest) ToStudent() students.Student{
	return students.Student{
		FirstName: r.FirstName,
		LastName: r.LastName,
		Email: r.Email,
		Password: r.Password,
		Adress: r.Adress,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

type UpdateStudentRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Adress    string `json:"address"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (r *UpdateStudentRequest) ToStudent(id string) students.Student{
	return students.Student{
		ID: id,
		FirstName: r.FirstName,
		LastName: r.LastName,
		Adress: r.Adress,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}