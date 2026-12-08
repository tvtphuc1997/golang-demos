package account

import "time"

type CreateRequest struct {
	Name           string `json:"name" binding:"required,max=50"`
	Type           string `json:"type" binding:"required,oneof=cash bank credit ewallet"`
	OpeningBalance int64  `json:"openingBalance"`
	Color          string `json:"color" binding:"omitempty,hexcolor"`
	Icon           string `json:"icon" binding:"omitempty,max=40"`
}

type UpdateRequest struct {
	Name           string `json:"name" binding:"required,max=50"`
	Type           string `json:"type" binding:"required,oneof=cash bank credit ewallet"`
	OpeningBalance int64  `json:"openingBalance"`
	Color          string `json:"color" binding:"omitempty,hexcolor"`
	Icon           string `json:"icon" binding:"omitempty,max=40"`
	Archived       bool   `json:"archived"`
}

type Response struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	OpeningBalance int64     `json:"openingBalance"`
	Balance        int64     `json:"balance"`
	Color          string    `json:"color"`
	Icon           string    `json:"icon"`
	Archived       bool      `json:"archived"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

func toResponse(a *Account, net int64) Response {
	return Response{
		ID:             a.ID.Hex(),
		Name:           a.Name,
		Type:           a.Type,
		OpeningBalance: a.OpeningBalance,
		Balance:        a.OpeningBalance + net,
		Color:          a.Color,
		Icon:           a.Icon,
		Archived:       a.Archived,
		CreatedAt:      a.CreatedAt,
		UpdatedAt:      a.UpdatedAt,
	}
}
