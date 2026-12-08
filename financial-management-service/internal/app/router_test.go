package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/account"
	"financial-management-service/internal/auth"
	"financial-management-service/internal/budget"
	"financial-management-service/internal/category"
	"financial-management-service/internal/config"
	"financial-management-service/internal/dashboard"
	"financial-management-service/internal/platform/token"
	"financial-management-service/internal/transaction"
)

type fakeAccountService struct{ account.Service }

func (fakeAccountService) List(context.Context, bson.ObjectID) ([]account.Response, error) {
	return []account.Response{{ID: "a1", Name: "Wallet", Balance: 1000}}, nil
}

func (fakeAccountService) Create(_ context.Context, _ bson.ObjectID, req account.CreateRequest) (*account.Response, error) {
	return &account.Response{ID: "new", Name: req.Name, Type: req.Type}, nil
}

func newTestRouter(t *testing.T) (*gin.Engine, *token.Manager) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tokens := token.NewManager("test-secret", time.Hour)
	cfg := config.Config{CORSOrigins: []string{"http://localhost:4200"}}

	router := newRouter(cfg, tokens, handlers{
		auth:        auth.NewHandler(nil),
		account:     account.NewHandler(fakeAccountService{}),
		category:    category.NewHandler(nil),
		transaction: transaction.NewHandler(nil),
		budget:      budget.NewHandler(nil),
		dashboard:   dashboard.NewHandler(nil),
	})
	return router, tokens
}

func send(router http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func errorOf(t *testing.T, rec *httptest.ResponseRecorder) (code, message string) {
	t.Helper()
	var body struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %s", rec.Body.String())
	}
	return body.Error.Code, body.Error.Message
}

func TestHealthz(t *testing.T) {
	router, _ := newTestRouter(t)
	if rec := send(router, http.MethodGet, "/healthz", "", ""); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestProtectedRouteNeedsToken(t *testing.T) {
	router, _ := newTestRouter(t)

	rec := send(router, http.MethodGet, "/api/v1/accounts", "", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if code, _ := errorOf(t, rec); code != "UNAUTHORIZED" {
		t.Errorf("code = %q, want UNAUTHORIZED", code)
	}
}

func TestListAccountsWithValidToken(t *testing.T) {
	router, tokens := newTestRouter(t)
	signed, _, _ := tokens.Generate(bson.NewObjectID().Hex())

	rec := send(router, http.MethodGet, "/api/v1/accounts", signed, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Data []account.Response `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Data) != 1 {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestValidationMessageUsesJSONFieldName(t *testing.T) {
	router, tokens := newTestRouter(t)
	signed, _, _ := tokens.Generate(bson.NewObjectID().Hex())

	rec := send(router, http.MethodPost, "/api/v1/accounts", signed, `{"name":"Wallet","type":"gold"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	code, message := errorOf(t, rec)
	if code != "VALIDATION_ERROR" || message != "type must be one of: cash, bank, credit, ewallet." {
		t.Errorf("got %s %q", code, message)
	}
}

func TestErrorMessageFollowsAcceptLanguage(t *testing.T) {
	router, _ := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil)
	req.Header.Set("Accept-Language", "vi-VN,vi;q=0.9")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if _, message := errorOf(t, rec); message != "Bạn chưa đăng nhập." {
		t.Errorf("message = %q, want the Vietnamese text", message)
	}
}

func TestUnknownRouteReturnsJSON404(t *testing.T) {
	router, _ := newTestRouter(t)

	rec := send(router, http.MethodGet, "/api/v1/nope", "", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if code, _ := errorOf(t, rec); code != "NOT_FOUND" {
		t.Errorf("code = %q, want NOT_FOUND", code)
	}
}

func TestCORSAllowsTheUI(t *testing.T) {
	router, _ := newTestRouter(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/accounts", nil)
	req.Header.Set("Origin", "http://localhost:4200")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:4200" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	router, tokens := newTestRouter(t)
	tok, _, err := tokens.Generate(bson.NewObjectID().Hex())
	if err != nil {
		t.Fatal(err)
	}
	body := `{"name":"` + strings.Repeat("a", maxBodyBytes) + `","type":"cash"}`
	rec := send(router, http.MethodPost, "/api/v1/accounts", tok, body)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, body = %.200s", rec.Code, rec.Body.String())
	}
}
