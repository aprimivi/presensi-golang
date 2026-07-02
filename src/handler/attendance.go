package handler

import (
	"net/http"
	"presensi-golang/src/model"
	"presensi-golang/src/repository"
	"presensi-golang/src/request"
	"time"

	"github.com/gin-gonic/gin"
)

type AttendanceHandler struct {
	attendanceRepo *repository.AttendanceRepository
	userRepo       *repository.UserRepository
}

func NewAttendanceHandler(ar *repository.AttendanceRepository, ur *repository.UserRepository) *AttendanceHandler {
	return &AttendanceHandler{attendanceRepo: ar, userRepo: ur}
}

func respond(c *gin.Context, code int, success bool, message string, data any) {
	c.JSON(code, gin.H{"success": success, "message": message, "data": data})
}

func (h *AttendanceHandler) ClockIn(c *gin.Context) {
	var req request.ClockInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	now := time.Now()
	today := now.Format("2006-01-02")

	existing, err := h.attendanceRepo.FindByUserAndDate(req.UserID, today)
	if err != nil {
		respond(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}
	if existing != nil {
		respond(c, http.StatusBadRequest, false, "sudah clock-in hari ini", nil)
		return
	}

	user, err := h.userRepo.FindByID(req.UserID)
	if err != nil {
		respond(c, http.StatusBadRequest, false, "user tidak ditemukan", nil)
		return
	}

	shiftStart, err := time.Parse("15:04", user.Shift.StartTime)
	if err != nil {
		respond(c, http.StatusInternalServerError, false, "format start_time shift tidak valid", nil)
		return
	}
	shiftStartToday := time.Date(now.Year(), now.Month(), now.Day(),
		shiftStart.Hour(), shiftStart.Minute(), 0, 0, now.Location())

	status := "ON_TIME"
	if now.After(shiftStartToday) {
		status = "LATE"
	}

	attendance := &model.Attendance{
		UserID:  req.UserID,
		Date:    today,
		ClockIn: now,
		Status:  status,
	}

	if err := h.attendanceRepo.Create(attendance); err != nil {
		respond(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	respond(c, http.StatusCreated, true, "clock-in berhasil", attendance)
}

func (h *AttendanceHandler) ClockOut(c *gin.Context) {
	var req request.ClockOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond(c, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	today := time.Now().Format("2006-01-02")

	attendance, err := h.attendanceRepo.FindByUserAndDate(req.UserID, today)
	if err != nil {
		respond(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	if attendance == nil {
		respond(c, http.StatusBadRequest, false, "belum clock-in hari ini", nil)
		return
	}

	if attendance.ClockOut != nil {
		respond(c, http.StatusBadRequest, false, "sudah clock-out hari ini", nil)
		return
	}

	now := time.Now()
	attendance.ClockOut = &now
	if err := h.attendanceRepo.Update(attendance); err != nil {
		respond(c, http.StatusInternalServerError, false, err.Error(), nil)
		return
	}

	respond(c, http.StatusOK, true, "clock-out berhasil", attendance)
}
