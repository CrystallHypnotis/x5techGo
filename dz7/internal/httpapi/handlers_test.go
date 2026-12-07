package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"example.com/lesson9practice/internal/repository"
	"example.com/lesson9practice/internal/service"
)

func TestCreateAndReadOrder(t *testing.T) {
	router := New(service.New(repository.New()), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", strings.NewReader(`{"customer":"Дед Мороз"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, expected 201", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Location") != "/api/v1/orders/1" {
		t.Fatalf("Location = %q, expected /api/v1/orders/1", rec.Header().Get("Location"))
	}
	var order OrderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatal(err)
	}
	if order.ID != 1 || order.Customer != "Дед Мороз" || order.Status != "new" {
		t.Fatalf("created order = %+v", order)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/orders/1", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, expected 200", rec.Code)
	}
	var got OrderResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got != order {
		t.Fatalf("read order = %+v, expected %+v", got, order)
	}
}

func TestListOrders(t *testing.T) {
	router := New(service.New(repository.New()), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("status = %d, body = %s, expected 200 []", rec.Code, rec.Body)
	}

	for _, customer := range []string{"Боб1", "Боб2", "Боб3"} {
		req = httptest.NewRequest(http.MethodPost, "/api/v1/orders", strings.NewReader(`{"customer":"`+customer+`"}`))
		req.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create status = %d, expected 201", rec.Code)
		}
	}

	tests := []struct {
		path        string
		expectedIds []int
	}{
		{path: "/api/v1/orders?limit=2&offset=0", expectedIds: []int{1, 2}},
		{path: "/api/v1/orders?limit=2&offset=2", expectedIds: []int{3}},
		{path: "/api/v1/orders?offset=" + strconv.Itoa(math.MaxInt), expectedIds: []int{}},
	}
	for _, test := range tests {
		req = httptest.NewRequest(http.MethodGet, test.path, nil)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, expected 200", test.path, rec.Code)
		}
		var orders []OrderResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &orders); err != nil {
			t.Fatal(err)
		}
		if len(orders) != len(test.expectedIds) {
			t.Fatalf("GET %s: got %d orders, expected %d", test.path, len(orders), len(test.expectedIds))
		}
		for i, id := range test.expectedIds {
			if orders[i].ID != id {
				t.Errorf("GET %s: order ID = %d, expected %d", test.path, orders[i].ID, id)
			}
		}
	}
}

func TestListOrdersInvalidQuery(t *testing.T) {
	tests := []string{
		"/api/v1/orders?limit=",
		"/api/v1/orders?limit=aaaaaa",
		"/api/v1/orders?limit=0",
		"/api/v1/orders?limit=101",
		"/api/v1/orders?offset=",
		"/api/v1/orders?offset=aaa",
		"/api/v1/orders?offset=-1",
		"/api/v1/orders?offset=" + strconv.Itoa(math.MaxInt) + "1",
		"/api/v1/orders?limit=1&limit=2",
		"/api/v1/orders?offset=1&offset=2",
		"/api/v1/orders?kekw=1",
	}
	for _, test := range tests {
		router := New(service.New(repository.New()), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
		req := httptest.NewRequest(http.MethodGet, test, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("test = %q: status = %d, expected 400", test, rec.Code)
		}
		var response ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Code != "INVALID_QUERY" {
			t.Errorf("test = %q: invalid error response %s", test, rec.Body.String())
		}
	}
}
