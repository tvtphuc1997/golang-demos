package budget

import "time"

type ListQuery struct {
	Month string `form:"month" binding:"omitempty,datetime=2006-01"`
}

type CreateRequest struct {
	CategoryID string `json:"categoryId" binding:"required"`
	Month      string `json:"month" binding:"required,datetime=2006-01"`
	Amount     int64  `json:"amount" binding:"gt=0"`
}

type UpdateRequest struct {
	Amount int64 `json:"amount" binding:"gt=0"`
}

type Response struct {
	ID         string    `json:"id"`
	CategoryID string    `json:"categoryId"`
	Month      string    `json:"month"`
	Amount     int64     `json:"amount"`
	Spent      int64     `json:"spent"`
	Remaining  int64     `json:"remaining"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func toResponse(b *Budget, spent int64) Response {
	return Response{
		ID:         b.ID.Hex(),
		CategoryID: b.CategoryID.Hex(),
		Month:      b.Month,
		Amount:     b.Amount,
		Spent:      spent,
		Remaining:  b.Amount - spent,
		CreatedAt:  b.CreatedAt,
		UpdatedAt:  b.UpdatedAt,
	}
}
