package request

type ClockInRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}
