package service

import (
	"context"
	"time"

	"slices"

	"example.com/order-service/internal/order"
)

func calcTotalSum(items []order.Item) int64 {
	var sum int64
	for index, _ := range items {
		sum += items[index].Price * int64(items[index].Quantity)
	}

	return sum
}

type Notifier interface {
	Enqueue(ctx context.Context, value order.Order) error
}

type OrderService struct {
	repository order.Repository
	notifier   Notifier
}

func NewOrderService(repository order.Repository, notifier Notifier) *OrderService {
	service := &OrderService{repository: repository, notifier: notifier}
	return service
}

func (s *OrderService) Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error) {
	// TODO: validate input, calculate total, set initial status and history,
	// then save the order through the repository interface.
	moment := time.Now()

	err := order.ValidateCreateOrder(input)
	if err != nil {
		return order.Order{}, order.ErrInvalidOrder
	}

	var preNewOrder = order.Order{
		Items:      input.Items,
		TotalPrice: calcTotalSum(input.Items),
		Status:     order.StatusNew,
		CreatedAt:  moment,
		History: []order.StatusChange{
			{
				Status:    order.StatusNew,
				ChangedAt: moment,
			},
		},
	}

	newOrder, err := s.repository.Create(ctx, preNewOrder)
	if err != nil {
		return order.Order{}, err
	}
	if err := s.notifier.Enqueue(ctx, newOrder); err != nil {
		return newOrder, err
	}
	return newOrder, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int64) (order.Order, error) {
	// TODO: implement the scenario through the repository interface.
	result, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return order.Order{}, err
	}
	return result, nil
}

func (s *OrderService) List(ctx context.Context) ([]order.Order, error) {
	// TODO: implement the scenario through the repository interface.
	result, err := s.repository.List(ctx)
	if err != nil {
		return []order.Order{}, err
	}
	return result, nil
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error) {
	return s.repository.Update(ctx, id, status)
}

func (s *OrderService) History(ctx context.Context, id int64) ([]order.StatusChange, error) {
	// TODO: return status changes in chronological order.
	target, err := s.GetByID(ctx, id)
	if err != nil {
		return []order.StatusChange{}, err
	}

	copyHistory := slices.Clone(target.History)

	return copyHistory, nil
}
