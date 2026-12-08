package category

import (
	"time"

	"financial-management-service/internal/platform/i18n"
)

type ListQuery struct {
	Type string `form:"type" binding:"omitempty,oneof=income expense"`
}

const maxNameLength = 50

type CreateRequest struct {
	Names map[string]string `json:"names" binding:"required"`
	Type  string            `json:"type" binding:"required,oneof=income expense"`
	Icon  string            `json:"icon" binding:"omitempty,max=40"`
	Color string            `json:"color" binding:"omitempty,hexcolor"`
}

type UpdateRequest struct {
	Names map[string]string `json:"names" binding:"required"`
	Icon  string            `json:"icon" binding:"omitempty,max=40"`
	Color string            `json:"color" binding:"omitempty,hexcolor"`
}

type Response struct {
	ID        string            `json:"id"`
	Key       string            `json:"key,omitempty"`
	Name      string            `json:"name"`
	Names     map[string]string `json:"names,omitempty"`
	Type      string            `json:"type"`
	Icon      string            `json:"icon"`
	Color     string            `json:"color"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

func toResponse(c *Category, lang i18n.Lang) Response {
	return Response{
		ID:        c.ID.Hex(),
		Key:       c.Key,
		Name:      c.displayName(lang),
		Names:     c.names(),
		Type:      c.Type,
		Icon:      c.Icon,
		Color:     c.Color,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}
