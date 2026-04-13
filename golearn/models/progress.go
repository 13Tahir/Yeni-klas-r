package models

import "gorm.io/gorm"

type Progress struct {
	gorm.Model
	UserID    uint `gorm:"not null" json:"user_id"`
	CourseID  uint `gorm:"not null" json:"course_id"`
	LessonID  uint `gorm:"not null" json:"lesson_id"`
	IsCompleted bool `gorm:"default:false" json:"is_completed"`
}
