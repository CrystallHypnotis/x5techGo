package memory_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
	_ "github.com/lib/pq"
)

func containsOrderID(orders []order.Order, id int64) bool {
	for _, value := range orders {
		if value.ID == id {
			return true
		}
	}
	return false
}

func TestPostgresOrderLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	repository, err := memory.NewOrderRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Init(ctx); err != nil {
		t.Fatalf("initialize repository: %v", err)
	}

	baseline, err := repository.List(ctx)
	if err != nil {
		t.Fatalf("list orders before test: %v", err)
	}

	created, err := repository.Create(ctx, order.Order{
		Items:      []order.Item{{Name: "Integration item", Quantity: 2, Price: 125}},
		TotalPrice: 250,
		Status:     order.StatusNew,
		CreatedAt:  time.Now().UTC(),
		History:    []order.StatusChange{{Status: order.StatusNew, ChangedAt: time.Now().UTC()}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	defer func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM orders WHERE id = $1`, created.ID)
	}()

	byID, err := repository.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get order by ID: %v", err)
	}
	if byID.ID != created.ID || byID.TotalPrice != 250 || byID.Status != order.StatusNew {
		t.Fatalf("unexpected order from GetByID: %+v", byID)
	}
	if len(byID.Items) != 1 || byID.Items[0] != (order.Item{Name: "Integration item", Quantity: 2, Price: 125}) {
		t.Fatalf("unexpected items from GetByID: %+v", byID.Items)
	}
	if len(byID.History) != 1 || byID.History[0].Status != order.StatusNew {
		t.Fatalf("unexpected initial history: %+v", byID.History)
	}

	listed, err := repository.List(ctx)
	if err != nil {
		t.Fatalf("list orders after create: %v", err)
	}
	if !containsOrderID(listed, created.ID) {
		t.Fatalf("List() does not contain created order %d", created.ID)
	}

	if _, err := repository.Update(ctx, created.ID, order.StatusCompleted); !errors.Is(err, order.ErrInvalidStatusTransition) {
		t.Fatalf("invalid transition error = %v, want %v", err, order.ErrInvalidStatusTransition)
	}
	unchanged, err := repository.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("read order after rejected transition: %v", err)
	}
	if unchanged.Status != order.StatusNew || len(unchanged.History) != 1 {
		t.Fatalf("invalid transition changed persisted order: %+v", unchanged)
	}

	updated, err := repository.Update(ctx, created.ID, order.StatusProcessing)
	if err != nil {
		t.Fatalf("valid transition: %v", err)
	}
	if updated.Status != order.StatusProcessing || len(updated.History) != 2 || updated.History[1].Status != order.StatusProcessing {
		t.Fatalf("valid transition did not update status and history: %+v", updated)
	}

	if _, err := db.ExecContext(ctx, `DELETE FROM orders WHERE id = $1`, created.ID); err != nil {
		t.Fatalf("delete test order: %v", err)
	}
	remaining, err := repository.List(ctx)
	if err != nil {
		t.Fatalf("list orders after delete: %v", err)
	}
	if containsOrderID(remaining, created.ID) {
		t.Fatalf("deleted order %d is still returned by List()", created.ID)
	}
	if len(remaining) != len(baseline) {
		t.Fatalf("List() length after delete = %d, baseline was %d", len(remaining), len(baseline))
	}
}
