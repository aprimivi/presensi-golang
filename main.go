package main

import (
	"log"
	"time"

	"presensi-golang/src/handler"
	"presensi-golang/src/middleware"
	"presensi-golang/src/model"
	"presensi-golang/src/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, err := gorm.Open(sqlite.Open("attendance.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal buka database:", err)
	}

	db.AutoMigrate(&model.Shift{}, &model.User{}, &model.Attendance{})

	seedDatabase(db)

	attendanceRepo := repository.NewAttendanceRepository(db)
	userRepo := repository.NewUserRepository(db)
	attendanceHandler := handler.NewAttendanceHandler(attendanceRepo, userRepo)

	limiter := middleware.NewRateLimiter(rate.Every(12*time.Second), 5)

	r := gin.Default()

	api := r.Group("/api/attendance")
	api.Use(limiter.Middleware())
	{
		api.POST("/clock-in", attendanceHandler.ClockIn)
		api.POST("/clock-out", attendanceHandler.ClockOut)
	}

	log.Println("Server jalan di http://localhost:8080")
	r.Run(":8080")
}

func seedDatabase(db *gorm.DB) {
	var count int64

	db.Model(&model.Shift{}).Count(&count)
	if count == 0 {
		db.Create(&[]model.Shift{
			{Name: "Shift Pagi", StartTime: "08:00", EndTime: "17:00"},
			{Name: "Shift Siang", StartTime: "13:00", EndTime: "22:00"},
		})
	}

	db.Model(&model.User{}).Count(&count)
	if count == 0 {
		db.Create(&[]model.User{
			{Name: "Apri", Email: "apri@example.com", ShiftID: 1},
		})
	}
}
