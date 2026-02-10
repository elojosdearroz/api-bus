package service

import (
	"github.com/elojosdearroz/api-bus/modules/students"
	"github.com/elojosdearroz/api-bus/modules/students/internal/ports"
)

type StudentService struct{
	repo ports.IStudentRepository
}

func NewStudentService(repo ports.IStudentRepository)(service *StudentService){
	return &StudentService{
		repo: repo,
	}
}

func(s *StudentService) Register(student *students.Student) (*students.Student, error){
	return s.repo.Create(student)
}

func(s *StudentService) GetAll()([]*students.Student, error){
	return s.repo.GetAll()
}

func(s *StudentService) GetByID(id string)(*students.Student, error){
	return s.repo.GetByID(id)
}

func(s *StudentService) Update(student *students.Student)(*students.Student, error){
	return s.repo.Update(student)
}

func(s *StudentService) Delete(id string)error{
	return s.repo.Delete(id)
}