package ports

import (
	"github.com/elojosdearroz/api-bus/modules/students"
)

type IStudentRepository interface{
	Create(student *students.Student) (*students.Student, error)
	Update(student *students.Student) (*students.Student, error)
	GetAll()([]*students.Student, error)
	GetByID(id string)(*students.Student, error)
	Delete(id string) error
}

