package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"example.com/order-service/internal/order"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) (*OrderRepository, error) {
	if db == nil {
		return nil, errors.New("order repository: nil database")
	}
	return &OrderRepository{db: db}, nil
}

func (r *OrderRepository) loadItems(ctx context.Context, orderID int64) ([]order.Item, error) {
	const query = `
		SELECT name, quantity, price
		FROM order_items
		WHERE order_id = $1
		ORDER BY item_number
	`

	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("Order items: %w", err)
	}
	defer rows.Close()

	items := make([]order.Item, 0)
	for rows.Next() {
		var item order.Item
		if err := rows.Scan(&item.Name, &item.Quantity, &item.Price); err != nil {
			return nil, fmt.Errorf("Order item data: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Order items iterate: %w", err)
	}
	return items, nil
}

func (r *OrderRepository) Init(ctx context.Context) error {
	if err := r.db.PingContext(ctx); err != nil {
		return fmt.Errorf("Ping PostgreSQL: %w", err)
	}

	const query = `
		SELECT table_name, column_name, udt_name
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		AND ((table_name = 'orders' AND column_name IN ('id', 'total_price', 'status', 'history', 'created_at'))
		OR (table_name = 'order_items' AND column_name IN ('order_id', 'item_number', 'name', 'quantity', 'price')))
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("PostgreSQL schema request: %w", err)
	}
	defer rows.Close()

	type columnSpec struct {
		table, name, udt string
	}
	expected := map[columnSpec]bool{
		{table: "orders", name: "id", udt: "int8"}:                false,
		{table: "orders", name: "total_price", udt: "int8"}:       false,
		{table: "orders", name: "status", udt: "text"}:            false,
		{table: "orders", name: "history", udt: "jsonb"}:          false,
		{table: "orders", name: "created_at", udt: "timestamptz"}: false,
		{table: "order_items", name: "order_id", udt: "int8"}:     false,
		{table: "order_items", name: "item_number", udt: "int4"}:  false,
		{table: "order_items", name: "name", udt: "text"}:         false,
		{table: "order_items", name: "quantity", udt: "int4"}:     false,
		{table: "order_items", name: "price", udt: "int8"}:        false,
	}

	for rows.Next() {
		var table, name, udt string
		if err := rows.Scan(&table, &name, &udt); err != nil {
			return fmt.Errorf("PostgreSQL schema request: %w", err)
		}
		key := columnSpec{table: table, name: name, udt: udt}
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("PostgreSQL schema iterate: %w", err)
	}
	for column, found := range expected {
		if !found {
			return fmt.Errorf("Database schema mismatch: %s.%s (expected %s)", column.table, column.name, column.udt)
		}
	}
	return nil
}

func (r *OrderRepository) Create(ctx context.Context, value order.Order) (order.Order, error) {
	history, err := json.Marshal(value.History)
	if err != nil {
		return order.Order{}, fmt.Errorf("Encode order history: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return order.Order{}, fmt.Errorf("Create order transaction: %w", err)
	}
	defer tx.Rollback()

	const insertOrder = `
		INSERT INTO orders (total_price, status, history, created_at)
		VALUES ($1, $2, $3::jsonb, $4)
		RETURNING id
	`

	if err := tx.QueryRowContext(ctx, insertOrder, value.TotalPrice, value.Status, string(history), value.CreatedAt).Scan(&value.ID); err != nil {
		return order.Order{}, fmt.Errorf("Insert order: %w", err)
	}

	const insertItem = `
		INSERT INTO order_items (order_id, item_number, name, quantity, price)
		VALUES ($1, $2, $3, $4, $5)
	`
	for i, item := range value.Items {
		if _, err := tx.ExecContext(ctx, insertItem, value.ID, i+1, item.Name, item.Quantity, item.Price); err != nil {
			return order.Order{}, fmt.Errorf("Insert order item %d: %w", i+1, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return order.Order{}, fmt.Errorf("Commit create order: %w", err)
	}
	return value, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id int64) (order.Order, error) {
	var result order.Order
	var history []byte

	const query = `
		SELECT id, total_price, status, history, created_at
		FROM orders
		WHERE id = $1
	`
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&result.ID,
		&result.TotalPrice,
		&result.Status,
		&history,
		&result.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return order.Order{}, order.ErrOrderNotFound
		}
		return order.Order{}, fmt.Errorf("GetByID order: %w", err)
	}
	if err := json.Unmarshal(history, &result.History); err != nil {
		return order.Order{}, fmt.Errorf("Decode order history: %w", err)
	}
	items, err := r.loadItems(ctx, id)
	if err != nil {
		return order.Order{}, err
	}
	result.Items = items
	return result, nil
}

func (r *OrderRepository) List(ctx context.Context) ([]order.Order, error) {
	const query = `
		SELECT id, total_price, status, history, created_at
		FROM orders
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("Orders list: %w", err)
	}
	defer rows.Close()

	result := make([]order.Order, 0)
	for rows.Next() {
		var value order.Order
		var history []byte
		if err := rows.Scan(&value.ID, &value.TotalPrice, &value.Status, &history, &value.CreatedAt); err != nil {
			return nil, fmt.Errorf("Scan order: %w", err)
		}
		if err := json.Unmarshal(history, &value.History); err != nil {
			return nil, fmt.Errorf("Decode order history: %w", err)
		}
		items, err := r.loadItems(ctx, value.ID)
		if err != nil {
			return nil, err
		}
		value.Items = items
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Orders iterate: %w", err)
	}
	return result, nil
}

func (r *OrderRepository) Update(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return order.Order{}, fmt.Errorf("Begin update order transaction: %w", err)
	}
	defer tx.Rollback()

	var value order.Order
	var historyJSON []byte
	const selectQuery = `
		SELECT id, total_price, status, history, created_at
		FROM orders
		WHERE id = $1
		FOR UPDATE
	`
	if err := tx.QueryRowContext(ctx, selectQuery, id).Scan(
		&value.ID,
		&value.TotalPrice,
		&value.Status,
		&historyJSON,
		&value.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return order.Order{}, order.ErrOrderNotFound
		}
		return order.Order{}, fmt.Errorf("read order before update: %w", err)
	}

	if err := order.ValidateStatusTransition(value.Status, status); err != nil {
		return order.Order{}, err
	}
	if err := json.Unmarshal(historyJSON, &value.History); err != nil {
		return order.Order{}, fmt.Errorf("Decode order history: %w", err)
	}

	value.Status = status
	value.History = append(value.History, order.StatusChange{
		Status:    status,
		ChangedAt: time.Now(),
	})
	history, err := json.Marshal(value.History)
	if err != nil {
		return order.Order{}, fmt.Errorf("encode order history: %w", err)
	}

	const updateQuery = `
		UPDATE orders
		SET status = $2, history = $3::jsonb
		WHERE id = $1
	`
	if _, err := tx.ExecContext(ctx, updateQuery, id, status, string(history)); err != nil {
		return order.Order{}, fmt.Errorf("update order: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return order.Order{}, fmt.Errorf("commit order update: %w", err)
	}
	return value, nil
}
