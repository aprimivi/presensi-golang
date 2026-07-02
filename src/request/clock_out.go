package request

type ClockOutRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}
