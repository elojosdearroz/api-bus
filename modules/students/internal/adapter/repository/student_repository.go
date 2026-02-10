package repository

import (
	"time"

	"github.com/elojosdearroz/api-bus/modules/students"
	"github.com/elojosdearroz/api-bus/pkg/uniqueid"
	"gorm.io/gorm"
)

type StudentRepository struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB)(repo *StudentRepository){
	return &StudentRepository{
		db: db,
	}
}

func(r *StudentRepository) Create(student *students.Student)(*students.Student, error){
	var err error
	student.ID, err = uniqueid.GeneratePK("stud")
	if err != nil{
		return nil, err
	}
	now := time.Now()
	student.CreatedAt = now
	student.UpdatedAt = now
	student.NumberTickets = 0

	res := r.db.Create(student)
	if res.Error != nil{
		return nil, res.Error
	}
	return student, nil
}

func(r *StudentRepository) GetAll()([]*students.Student, error){
	var students []*students.Student
	res := r.db.Find(&students)
	if res.Error != nil{
		return nil, res.Error
	}
	return students, nil
}

func(r *StudentRepository) GetByID(id string)(*students.Student, error){
	var student students.Student
	res := r.db.First(&student,"id=?",id)
	if res.Error != nil{
		return nil, res.Error
	}
	return &student, nil
}

func(r *StudentRepository) Update(student *students.Student) (*students.Student, error){
	var studentUpdate students.Student
	student.UpdatedAt = time.Now()

	res := r.db.Model(&studentUpdate).Where("id=?", student.ID).Updates(student)
	if res.RowsAffected == 0{
		return nil, res.Error
	}
	return student, nil
}

func(r *StudentRepository) Delete(id string) error{
	var studentDelete students.Student
	res := r.db.Where("id=?",id).Delete(&studentDelete)
	if res.RowsAffected == 0{
		return res.Error
	}
	return nil
}