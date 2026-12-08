package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/account"
	"financial-management-service/internal/app"
	"financial-management-service/internal/budget"
	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/transaction"
)

type summary struct {
	accounts, transactions, budgets int
}

type generator struct {
	services app.Services
	userID   bson.ObjectID
	months   int
	rnd      *rand.Rand

	accounts   map[string]string
	categories map[string]string
	count      summary
}

func newGenerator(services app.Services, userID bson.ObjectID, months int) *generator {
	return &generator{
		services: services,
		userID:   userID,
		months:   max(months, 1),
		rnd:      rand.New(rand.NewPCG(2026, 12)),
	}
}

func (g *generator) run(ctx context.Context) (summary, error) {
	if err := g.loadCategories(ctx); err != nil {
		return summary{}, err
	}
	if err := g.createAccounts(ctx); err != nil {
		return summary{}, err
	}

	today := time.Now()
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -(g.months - 1), 0)
	for day := first; !day.After(today); day = day.AddDate(0, 0, 1) {
		if err := g.createDay(ctx, day, first); err != nil {
			return summary{}, err
		}
		if day.Day() == 1 {
			fmt.Printf("  %s ...\n", day.Format("2006-01"))
		}
	}

	if err := g.createBudgets(ctx, today); err != nil {
		return summary{}, err
	}
	return g.count, nil
}

func (g *generator) loadCategories(ctx context.Context) error {
	categories, err := g.services.Categories.List(ctx, g.userID, "")
	if err != nil {
		return err
	}
	g.categories = make(map[string]string, len(categories))
	for _, c := range categories {
		if c.Key != "" {
			g.categories[c.Key] = c.ID
		}
	}
	return nil
}

func (g *generator) createAccounts(ctx context.Context) error {
	accounts := []account.CreateRequest{
		{Name: "Vietcombank", Type: account.TypeBank, OpeningBalance: 35_000_000, Color: "#2F7F7A"},
		{Name: "Cash", Type: account.TypeCash, OpeningBalance: 3_000_000, Color: "#7E8C3A"},
		{Name: "MoMo", Type: account.TypeEwallet, OpeningBalance: 1_500_000, Color: "#A34D6D"},
		{Name: "Techcombank Savings", Type: account.TypeBank, OpeningBalance: 120_000_000, Color: "#2F6690"},
	}

	g.accounts = make(map[string]string, len(accounts))
	for _, req := range accounts {
		created, err := g.services.Accounts.Create(ctx, g.userID, req)
		if err != nil {
			return fmt.Errorf("create account %s: %w", req.Name, err)
		}
		g.accounts[req.Name] = created.ID
		g.count.accounts++
	}
	return nil
}

func (g *generator) createDay(ctx context.Context, day, first time.Time) error {
	weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
	monthsWorked := int(day.Sub(first).Hours() / 24 / 30)

	var items []item
	add := func(it item) { items = append(items, it) }

	switch day.Day() {
	case 1:
		add(item{"housing", "Vietcombank", 7_000_000, "Apartment rent"})
	case 3:
		add(item{"health", "Vietcombank", 500_000, "Gym membership"})
	case 5:
		salary := int64(25_000_000 + 1_000_000*(monthsWorked/6))
		add(item{"salary", "Vietcombank", salary, "Monthly salary"})
	case 10:
		add(item{"bills_utilities", "Vietcombank", g.amount(450_000, 1_300_000), "Electricity bill"})
		add(item{"bills_utilities", "Vietcombank", 250_000, "Internet (FPT)"})
	case 12:
		add(item{"bills_utilities", "Vietcombank", 200_000, "Phone plan"})
	case 15:
		add(item{"entertainment", "Vietcombank", 260_000, "Netflix"})
		if g.chance(0.7) {
			add(item{"other_income", "MoMo", g.amount(300_000, 1_200_000), g.pick("Friend paid back", "Cashback", "Sold old stuff")})
		}
	case 20:
		if g.chance(0.4) {
			add(item{"education", "Vietcombank", g.amount(300_000, 2_000_000), g.pick("Online course", "English class", "Books")})
		}
	case 28:
		if day.Month()%3 == 0 {
			add(item{"investment", "Techcombank Savings", g.amount(1_500_000, 3_500_000), "Savings interest"})
		}
	}

	if day.Month() == time.January && day.Day() == 20 {
		add(item{"bonus", "Vietcombank", g.amount(20_000_000, 30_000_000), "Tết bonus"})
	}
	if day.Month() == time.January && day.Day() == 28 {
		add(item{"gift", "Cash", g.amount(3_000_000, 6_000_000), "Lì xì"})
		add(item{"shopping", "Vietcombank", g.amount(2_000_000, 5_000_000), "Tết shopping"})
	}

	if !weekend {
		add(item{"food_drinks", g.pick("Vietcombank", "Vietcombank", "Cash"), g.amount(35_000, 85_000),
			g.pick("Phở", "Cơm tấm", "Bún chả", "Bánh mì", "Lunch with team", "Cơm văn phòng")})
		if g.chance(0.5) {
			add(item{"food_drinks", "Vietcombank", g.amount(25_000, 65_000), g.pick("Coffee", "Highlands Coffee", "Milk tea")})
		}
	} else if g.chance(0.6) {
		add(item{"food_drinks", "Vietcombank", g.amount(200_000, 650_000), g.pick("Dinner with friends", "Hotpot", "BBQ", "Family dinner")})
	}
	if day.Weekday() == time.Sunday {
		add(item{"food_drinks", "Vietcombank", g.amount(300_000, 900_000), "Groceries"})
	}

	if !weekend && g.chance(0.3) {
		add(item{"transport", "MoMo", g.amount(30_000, 120_000), "Grab"})
	}
	if day.Day()%10 == 0 {
		add(item{"transport", "Cash", g.amount(80_000, 150_000), "Gas"})
	}

	if g.chance(0.08) {
		add(item{"shopping", "Vietcombank", g.amount(150_000, 2_500_000), g.pick("Clothes", "Shopee order", "Shoes", "Home stuff", "Electronics")})
	}
	if weekend && g.chance(0.25) {
		add(item{"entertainment", "Vietcombank", g.amount(100_000, 500_000), g.pick("Movie", "Karaoke", "Concert", "Bowling")})
	}
	if g.chance(0.03) {
		add(item{"health", "Vietcombank", g.amount(150_000, 1_500_000), g.pick("Pharmacy", "Doctor visit", "Dental checkup")})
	}
	if g.chance(0.02) {
		add(item{"other_expense", "Cash", g.amount(50_000, 500_000), g.pick("Gift for a friend", "Charity", "Haircut")})
	}

	for _, it := range items {
		if err := g.save(ctx, day, it); err != nil {
			return err
		}
	}
	return nil
}

func (g *generator) createBudgets(ctx context.Context, today time.Time) error {
	limits := map[string]int64{
		"food_drinks":     6_000_000,
		"transport":       1_000_000,
		"shopping":        3_000_000,
		"entertainment":   1_200_000,
		"bills_utilities": 1_800_000,
		"health":          1_000_000,
	}

	for back := 5; back >= 0; back-- {
		month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -back, 0).Format(dateutil.MonthLayout)
		for name, amount := range limits {
			_, err := g.services.Budgets.Create(ctx, g.userID, budget.CreateRequest{
				CategoryID: g.categories[name],
				Month:      month,
				Amount:     amount,
			})
			if err != nil {
				return fmt.Errorf("create budget %s %s: %w", name, month, err)
			}
			g.count.budgets++
		}
	}
	return nil
}

type item struct {
	category string
	account  string
	amount   int64
	note     string
}

func (g *generator) save(ctx context.Context, day time.Time, it item) error {
	categoryID, ok := g.categories[it.category]
	if !ok {
		return fmt.Errorf("default category %q not found", it.category)
	}
	_, err := g.services.Transactions.Create(ctx, g.userID, transaction.SaveRequest{
		AccountID:  g.accounts[it.account],
		CategoryID: categoryID,
		Amount:     it.amount,
		Date:       day.Format(dateutil.DateLayout),
		Note:       it.note,
	})
	if err != nil {
		return fmt.Errorf("create transaction %q on %s: %w", it.note, day.Format(dateutil.DateLayout), err)
	}
	g.count.transactions++
	return nil
}

func (g *generator) amount(min, max int64) int64 {
	return (min + g.rnd.Int64N(max-min+1)) / 1000 * 1000
}

func (g *generator) chance(p float64) bool {
	return g.rnd.Float64() < p
}

func (g *generator) pick(options ...string) string {
	return options[g.rnd.IntN(len(options))]
}
