package dashboard

import "financial-management-service/internal/transaction"

type Query struct {
	Month string `form:"month" binding:"omitempty,datetime=2006-01"`
}

type TrendQuery struct {
	Month  string `form:"month" binding:"omitempty,datetime=2006-01"`
	Period string `form:"period" binding:"omitempty,oneof=week month year"`
}

type TrendPoint struct {
	Start   string `json:"start"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
}

type TrendResponse struct {
	Period string       `json:"period"`
	Points []TrendPoint `json:"points"`
}

type CategorySpending struct {
	CategoryID string `json:"categoryId"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	Color      string `json:"color"`
	Amount     int64  `json:"amount"`
}

type Response struct {
	Month              string                 `json:"month"`
	TotalBalance       int64                  `json:"totalBalance"`
	Income             int64                  `json:"income"`
	Expense            int64                  `json:"expense"`
	Net                int64                  `json:"net"`
	SpendingByCategory []CategorySpending     `json:"spendingByCategory"`
	RecentTransactions []transaction.Response `json:"recentTransactions"`
}
