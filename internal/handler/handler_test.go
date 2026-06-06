package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"wallet/internal/repository"
	"wallet/internal/service"
)

type stubService struct {
	balance int64
	err     error

	gotID     uuid.UUID
	gotOp     string
	gotAmount int64
	called    bool
}

func (s *stubService) Apply(_ context.Context, id uuid.UUID, op string, amount int64) (int64, error) {
	s.called = true
	s.gotID, s.gotOp, s.gotAmount = id, op, amount
	return s.balance, s.err
}

func (s *stubService) Balance(_ context.Context, id uuid.UUID) (int64, error) {
	s.called = true
	s.gotID = id
	return s.balance, s.err
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestOperateDeposit(t *testing.T) {
	stub := &stubService{balance: 1500}
	h := New(stub).Routes()

	id := uuid.New()
	body := `{"walletId":"` + id.String() + `","operationType":"DEPOSIT","amount":1000}`
	rec := do(t, h, http.MethodPost, "/api/v1/wallet", body)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (%s)", rec.Code, rec.Body)
	}
	if stub.gotID != id || stub.gotOp != "DEPOSIT" || stub.gotAmount != 1000 {
		t.Fatalf("service got %v %q %d", stub.gotID, stub.gotOp, stub.gotAmount)
	}

	var resp struct {
		Balance int64 `json:"balance"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Balance != 1500 {
		t.Fatalf("balance = %d, want 1500", resp.Balance)
	}
}

func TestOperateInsufficientFunds(t *testing.T) {
	stub := &stubService{err: repository.ErrInsufficientFunds}
	h := New(stub).Routes()

	body := `{"walletId":"` + uuid.New().String() + `","operationType":"WITHDRAW","amount":50}`
	rec := do(t, h, http.MethodPost, "/api/v1/wallet", body)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}

func TestOperateUnknownType(t *testing.T) {
	stub := &stubService{err: service.ErrUnknownOperation}
	h := New(stub).Routes()

	body := `{"walletId":"` + uuid.New().String() + `","operationType":"TRANSFER","amount":50}`
	rec := do(t, h, http.MethodPost, "/api/v1/wallet", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestOperateBadJSON(t *testing.T) {
	stub := &stubService{}
	h := New(stub).Routes()

	rec := do(t, h, http.MethodPost, "/api/v1/wallet", `{"walletId":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if stub.called {
		t.Fatal("service should not be called on a malformed body")
	}
}

func TestOperateMissingWalletID(t *testing.T) {
	stub := &stubService{}
	h := New(stub).Routes()

	rec := do(t, h, http.MethodPost, "/api/v1/wallet", `{"operationType":"DEPOSIT","amount":10}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if stub.called {
		t.Fatal("service should not be called without a wallet id")
	}
}

func TestBalanceOK(t *testing.T) {
	stub := &stubService{balance: 777}
	h := New(stub).Routes()

	id := uuid.New()
	rec := do(t, h, http.MethodGet, "/api/v1/wallets/"+id.String(), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if stub.gotID != id {
		t.Fatalf("service got id %v, want %v", stub.gotID, id)
	}
}

func TestBalanceNotFound(t *testing.T) {
	stub := &stubService{err: repository.ErrWalletNotFound}
	h := New(stub).Routes()

	rec := do(t, h, http.MethodGet, "/api/v1/wallets/"+uuid.New().String(), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestBalanceBadUUID(t *testing.T) {
	stub := &stubService{}
	h := New(stub).Routes()

	rec := do(t, h, http.MethodGet, "/api/v1/wallets/not-a-uuid", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if stub.called {
		t.Fatal("service should not be called for an invalid uuid")
	}
}
