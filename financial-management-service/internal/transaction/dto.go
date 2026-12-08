package transaction

import (
	"time"

	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/platform/pagination"
)

type SaveRequest struct {
	AccountID  string `json:"accountId" binding:"required"`
	CategoryID string `json:"categoryId" binding:"required"`
	Amount     int64  `json:"amount" binding:"gt=0"`
	Date       string `json:"date" binding:"required,datetime=2006-01-02"`
	Note       string `json:"note" binding:"max=255"`
}

type ListFilter struct {
	From       string `form:"from" binding:"omitempty,datetime=2006-01-02"`
	To         string `form:"to" binding:"omitempty,datetime=2006-01-02"`
	AccountID  string `form:"accountId"`
	CategoryID string `form:"categoryId"`
	Type       string `form:"type" binding:"omitempty,oneof=income expense"`
	Q          string `form:"q" binding:"max=100"`
	pagination.Params
}

type Response struct {
	ID         string    `json:"id"`
	AccountID  string    `json:"accountId"`
	CategoryID string    `json:"categoryId"`
	Type       string    `json:"type"`
	Amount     int64     `json:"amount"`
	Date       string    `json:"date"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func toResponse(t *Transaction) Response {
	return Response{
		ID:         t.ID.Hex(),
		AccountID:  t.AccountID.Hex(),
		CategoryID: t.CategoryID.Hex(),
		Type:       t.Type,
		Amount:     t.Amount,
		Date:       dateutil.FormatDate(t.Date),
		Note:       t.Note,
		CreatedAt:  t.CreatedAt,
		UpdatedAt:  t.UpdatedAt,
	}
}
