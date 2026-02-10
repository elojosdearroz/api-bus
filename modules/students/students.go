package students

import (
	"time"

	"gorm.io/gorm"
)

type Student struct {
	ID            string
	FirstName     string
	LastName      string
	Email         string
	Password      string
	Adress        string
	NumberTickets int
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

type IStudentService interface{
	GetAll() (result []*Student, err error)
	Register(student *Student) (*Student, error)
	GetByID(id string) (*Student, error)
	Update(student *Student) (*Student, error)
	Delete(id string) error
}