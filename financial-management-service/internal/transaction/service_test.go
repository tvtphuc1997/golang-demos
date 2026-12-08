package transaction

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/category"
	"financial-management-service/internal/platform/apperror"
)

type fakeRepo struct {
	Repository
	saved []*Transaction
}

func (r *fakeRepo) Create(_ context.Context, t *Transaction) error {
	r.saved = append(r.saved, t)
	return nil
}

type fakeAccounts struct{ owned map[bson.ObjectID]bool }

func (f fakeAccounts) EnsureExists(_ context.Context, _, id bson.ObjectID) error {
	if !f.owned[id] {
		return apperror.NotFound("account not found")
	}
	return nil
}

type fakeCategories struct {
	byID map[bson.ObjectID]*category.Response
}

func (f fakeCategories) Get(_ context.Context, _, id bson.ObjectID) (*category.Response, error) {
	if c, ok := f.byID[id]; ok {
		return c, nil
	}
	return nil, apperror.NotFound("category not found")
}

func newTestService() (*fakeRepo, Service, bson.ObjectID, bson.ObjectID) {
	accountID, salaryID := bson.NewObjectID(), bson.NewObjectID()
	repo := &fakeRepo{}
	svc := NewService(
		repo,
		fakeAccounts{owned: map[bson.ObjectID]bool{accountID: true}},
		fakeCategories{byID: map[bson.ObjectID]*category.Response{
			salaryID: {ID: salaryID.Hex(), Type: category.TypeIncome},
		}},
	)
	return repo, svc, accountID, salaryID
}

func TestCreateTakesTypeFromCategory(t *testing.T) {
	repo, svc, accountID, salaryID := newTestService()

	res, err := svc.Create(context.Background(), bson.NewObjectID(), SaveRequest{
		AccountID:  accountID.Hex(),
		CategoryID: salaryID.Hex(),
		Amount:     1500000,
		Date:       "2026-12-08",
		Note:       "  December salary  ",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if res.Type != TypeIncome {
		t.Errorf("type = %q, want %q", res.Type, TypeIncome)
	}
	if res.Date != "2026-12-08" {
		t.Errorf("date = %q, want 2026-12-08", res.Date)
	}
	if res.Note != "December salary" {
		t.Errorf("note = %q, want trimmed note", res.Note)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved %d transactions, want 1", len(repo.saved))
	}
}

func TestCreateRejectsAccountOfAnotherUser(t *testing.T) {
	repo, svc, _, salaryID := newTestService()

	_, err := svc.Create(context.Background(), bson.NewObjectID(), SaveRequest{
		AccountID:  bson.NewObjectID().Hex(),
		CategoryID: salaryID.Hex(),
		Amount:     100,
		Date:       "2026-12-08",
	})

	if !apperror.IsNotFound(err) {
		t.Fatalf("error = %v, want NotFound", err)
	}
	if len(repo.saved) != 0 {
		t.Error("nothing should be saved")
	}
}

func TestCreateRejectsInvalidIDs(t *testing.T) {
	_, svc, accountID, _ := newTestService()

	_, err := svc.Create(context.Background(), bson.NewObjectID(), SaveRequest{
		AccountID:  accountID.Hex(),
		CategoryID: "not-an-id",
		Amount:     100,
		Date:       "2026-12-08",
	})

	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeValidation {
		t.Fatalf("error = %v, want validation error", err)
	}
}

func TestBuildQueryMakesToDateInclusive(t *testing.T) {
	q, err := buildQuery(bson.NewObjectID(), ListFilter{From: "2026-12-01", To: "2026-12-31"}, ListFilter{}.Params.Normalize())
	if err != nil {
		t.Fatalf("buildQuery returned error: %v", err)
	}
	if got := q.To.Format("2006-01-02"); got != "2027-01-01" {
		t.Errorf("exclusive end = %s, want 2027-01-01", got)
	}
}
