package model

import "time"

type Attendance struct {
	ID       uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID   uint       `gorm:"not null;index" json:"user_id"`
	Date     string     `gorm:"type:varchar(10);not null;index" json:"date"`
	ClockIn  time.Time  `gorm:"not null" json:"clock_in"`
	ClockOut *time.Time `gorm:"default:null" json:"clock_out"`
	Status   string     `gorm:"type:varchar(10);not null" json:"status"`
}
