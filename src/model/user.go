package model

type User struct {
	ID      uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name    string `gorm:"type:varchar(100);not null" json:"name"`
	Email   string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	ShiftID uint   `gorm:"not null" json:"shift_id"`
	Shift   Shift  `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`
}
