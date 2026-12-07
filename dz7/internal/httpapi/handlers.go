package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/lesson9practice/internal/model"
	"example.com/lesson9practice/internal/repository"
	"example.com/lesson9practice/internal/service"
)

type Orders interface {
	Create(string) (model.Order, error)
	ByID(int) (model.Order, error)
	List(int, int) ([]model.Order, error)
}
type API struct {
	orders Orders
	logger *slog.Logger
}

func New(orders Orders, logger *slog.Logger) *API { return &API{orders: orders, logger: logger} }

// @Summary		Проверка статуса сервиса
// @Tags		status
// @Produce		json
// @Success		200	{object} StatusResponse
// @Router		/status [get]
func (a *API) status(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, StatusResponse{Status: "ok"})
}

// @Summary		Создание заказа
// @Tags		orders
// @Accept		json
// @Produce		json
// @Param		request body CreateOrderRequest true "Данные нового заказа"
// @Success		201	{object} OrderResponse
// @Failure		400	{object} ErrorResponse
// @Failure		413	{object} ErrorResponse
// @Failure		415	{object} ErrorResponse
// @Failure		500	{object} ErrorResponse
// @Router		/orders [post]
func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	// Указатель позволяет отличить null от объекта. Теги DTO сами не валидируют запрос.
	var in *CreateOrderRequest
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, err.status, err.message, err.code)
		return
	}
	if in == nil {
		writeError(w, 400, "body must be a JSON object", "INVALID_JSON")
		return
	}
	order, err := a.orders.Create(in.Customer)
	if errors.Is(err, service.ErrEmptyCustomer) {
		writeError(w, 400, "customer is required", "VALIDATION_ERROR")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/orders/"+strconv.Itoa(order.ID))
	writeJSON(w, 201, orderResponse(order))
}

// @Summary		Получение заказа
// @Tags		orders
// @Produce		json
// @Param		id path int64 true "ID заказа" minimum(1)
// @Success		200	{object} OrderResponse
// @Failure		400	{object} ErrorResponse
// @Failure		404	{object} ErrorResponse
// @Failure		500	{object} ErrorResponse
// @Router		/orders/{id} [get]
func (a *API) getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, 400, "id must be a positive integer", "INVALID_ID")
		return
	}
	order, err := a.orders.ByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, 404, "order not found", "ORDER_NOT_FOUND")
		return
	}
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	writeJSON(w, 200, orderResponse(order))
}

// @Summary		Список заказов
// @Tags		orders
// @Produce		json
// @Param		limit query int false "Максимум заказов в срезе" default(20) minimum(1) maximum(100)
// @Param		offset query int false "Начало среза списка" default(0) minimum(0)
// @Success		200	{array} OrderResponse
// @Failure		400	{object} ErrorResponse
// @Failure		500	{object} ErrorResponse
// @Router		/orders [get]
func (a *API) getOrdersList(w http.ResponseWriter, r *http.Request) {
	limit := 20
	offset := 0
	params := r.URL.Query()
	for param, values := range params {
		switch param {
		case "limit":
			if len(values) != 1 {
				writeError(w, 400, "duplicated query parameter", "INVALID_QUERY")
				return
			}
			parsedLimit, err := strconv.Atoi(values[0])
			if err != nil || parsedLimit < 1 || parsedLimit > 100 {
				writeError(w, 400, "limit must be an integer from 1 to 100", "INVALID_QUERY")
				return
			}
			limit = parsedLimit
		case "offset":
			if len(values) != 1 {
				writeError(w, 400, "duplicated query parameter", "INVALID_QUERY")
				return
			}
			parsedOffset, err := strconv.Atoi(values[0])
			if err != nil || parsedOffset < 0 {
				writeError(w, 400, "offset must be a non-negative integer", "INVALID_QUERY")
				return
			}
			offset = parsedOffset
		default:
			writeError(w, 400, "unknown query parameter", "INVALID_QUERY")
			return
		}
	}

	orders, err := a.orders.List(limit, offset)
	if err != nil {
		a.internalError(w, r, err)
		return
	}
	response := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		response = append(response, orderResponse(order))
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *API) internalError(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.ErrorContext(r.Context(), "order operation failed", "error", err)
	writeError(w, 500, "internal server error", "INTERNAL_ERROR")
}
