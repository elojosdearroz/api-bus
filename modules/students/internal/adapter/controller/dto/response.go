package dto

import (
	"time"

	"github.com/elojosdearroz/api-bus/modules/students"
)

type StudentResponse struct {
	ID            string `json:"id"`
	FirstName     string	`json:"first_name"`
	LastName      string	`json:"last_name"`
	Email         string	`json:"email"`
	Adress        string	`json:"adress"`
	NumberTickets int	`json:"number_tickets"`
	CreatedAt     time.Time	`json:"createdAt"`
	UpdatedAt     time.Time	`json:"updateAt"`
}

func FromStudentToResponse(student *students.Student) StudentResponse{
	return StudentResponse{
		ID: student.ID,
		FirstName: student.FirstName,
		LastName: student.LastName,
		Email: student.Email,
		Adress: student.Adress,
		NumberTickets: student.NumberTickets,
		CreatedAt: student.CreatedAt,
		UpdatedAt: student.UpdatedAt,
	}
}

func FromStudentListToResponse(students []*students.Student)[]StudentResponse{
	response := make([]StudentResponse,len(students))
	for i, student := range students{
		response[i] =
		FromStudentToResponse(student)
	}
	return response
}