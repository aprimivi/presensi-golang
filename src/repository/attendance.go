package repository

import (
	"presensi-golang/src/model"

	"gorm.io/gorm"
)

type AttendanceRepository struct {
	DB *gorm.DB
}

func NewAttendanceRepository(db *gorm.DB) *AttendanceRepository {
	return &AttendanceRepository{DB: db}
}

func (r *AttendanceRepository) FindByUserAndDate(userID uint, date string) (*model.Attendance, error) {
	var a model.Attendance
	err := r.DB.Where("user_id = ? AND date = ?", userID, date).First(&a).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &a, err
}

func (r *AttendanceRepository) Create(a *model.Attendance) error {
	return r.DB.Create(a).Error
}

func (r *AttendanceRepository) Update(a *model.Attendance) error {
	return r.DB.Save(a).Error
}
