package order

import (
	"slices"
	"strings"
)

var statusTransitions = map[Status][]Status{
	StatusNew:        {StatusProcessing, StatusCancelled},
	StatusProcessing: {StatusCompleted, StatusCancelled},
}

var validStatuses = []Status{
	StatusNew,
	StatusProcessing,
	StatusCompleted,
	StatusCancelled,
}

func ValidateStatusTransition(newStatus Status, status Status) error {
	if !slices.Contains(validStatuses, status) {
		return ErrInvalidStatus
	}
	allowed, ok := statusTransitions[newStatus]
	if !ok || !slices.Contains(allowed, status) {
		return ErrInvalidStatusTransition
	}

	return nil
}

func ValidateOrderItem(item Item) error {
	if strings.TrimSpace(item.Name) == "" || item.Quantity <= 0 || item.Price <= 0 {
		return ErrInvalidOrder
	}
	return nil
}

func ValidateCreateOrder(input CreateOrderInput) error {
	if len(input.Items) == 0 {
		return ErrInvalidOrder
	}

	for _, item := range input.Items {
		if err := ValidateOrderItem(item); err != nil {
			return err
		}
	}
	return nil
}
