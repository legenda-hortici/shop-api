package service

import (
	"orders-service/internal/dto"
	"orders-service/internal/storage/models"
	"orders-service/internal/storage/postgresql"
	"orders-service/pkg/jwt"
	"orders-service/pkg/validator"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type OrdersService interface {
	CreateOrder(ctx *fiber.Ctx) error
	AddItemToOrder(ctx *fiber.Ctx) error
	DeleteItemFromOrder(ctx *fiber.Ctx) error
	ClearOrder(ctx *fiber.Ctx) error
}

type ordersService struct {
	log       *zap.SugaredLogger
	repo      postgresql.OrdersRepository
	jwtSecret string
}

func NewOrdersService(log *zap.SugaredLogger, repo postgresql.OrdersRepository, jwtSecret string) OrdersService {
	return &ordersService{
		log:       log,
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

// @Summary Create order
// @Description Create a new order (requires authorization)
// @Tags orders
// @Accept json
// @Produce json
// @Param request body CreateOrderRequest true "Order info"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Router /v1/orders [post]
// @Security BearerAuth
func (s *ordersService) CreateOrder(ctx *fiber.Ctx) error {
	userID, err := jwt.ExtractUserIDFromToken(ctx, s.jwtSecret)
	if err != nil {
		s.log.Errorw("failed to extract user ID", "error", err)
		return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
	}

	var req CreateOrderRequest

	if err = ctx.BodyParser(&req); err != nil {
		s.log.Errorf("BodyParser Error: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	if vErr := validator.ValidateStruct(req); vErr != nil {
		s.log.Errorf("Validation Error: %v", vErr)
		return fiber.NewError(fiber.StatusBadRequest, "validation error")
	}

	orderItems := make([]models.OrderItem, 0)
	for _, item := range req.Items {
		orderItems = append(orderItems, models.OrderItem{
			ProductID: item.ProductId,
			Quantity:  item.Quantity,
			Price:     item.Price,
		})
	}

	order := models.Order{
		UserID: userID,
		Items:  orderItems,
	}

	orderID, err := s.repo.CreateOrderWithItems(ctx.Context(), order)
	if err != nil {
		s.log.Errorf("could not create order: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "could not create order")
	}

	response := dto.Response{
		Status: "success",
		Data:   orderID,
	}

	return ctx.Status(fiber.StatusCreated).JSON(response)
}

// @Summary Add item to order
// @Description Add a new item to an existing order (requires authorization)
// @Tags orders
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Param request body OrderItemRequest true "Order item info"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response "Invalid request or bad order ID"
// @Failure 401 {object} dto.Response "Unauthorized"
// @Failure 500 {object} dto.Response "Internal server error"
// @Router /v1/orders/{id} [post]
// @Security BearerAuth
func (s *ordersService) AddItemToOrder(ctx *fiber.Ctx) error {
	orderID, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		s.log.Errorw("failed to convert order ID to integer", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	var req OrderItemRequest
	if err = ctx.BodyParser(&req); err != nil {
		s.log.Errorf("invalid request body: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	orderItem := models.OrderItem{
		OrderID:   int64(orderID),
		ProductID: req.ProductId,
		Quantity:  req.Quantity,
		Price:     req.Price,
	}

	err = s.repo.AddItemToOrder(ctx.Context(), orderItem)
	if err != nil {
		s.log.Errorf("could not add item to order: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "could not add item to order")
	}

	response := dto.Response{
		Status: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Delete item from order
// @Description Remove an item from an existing order (requires authorization)
// @Tags orders
// @Accept json
// @Produce json
// @Param orderId path int true "Order ID"
// @Param itemId path int true "Item ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response "Invalid order ID or item ID"
// @Failure 401 {object} dto.Response "Unauthorized"
// @Failure 500 {object} dto.Response "Internal server error"
// @Router /v1/orders/{orderId}/items/{itemId} [delete]
// @Security BearerAuth
func (s *ordersService) DeleteItemFromOrder(ctx *fiber.Ctx) error {
	orderID, err := strconv.Atoi(ctx.Params("orderId"))
	if err != nil {
		s.log.Errorw("failed to convert order ID to integer", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	itemID, err := strconv.Atoi(ctx.Params("itemId"))
	if err != nil {
		s.log.Errorw("failed to convert order ID to integer", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	err = s.repo.DeleteItemFromOrder(ctx.Context(), int64(orderID), int64(itemID))
	if err != nil {
		s.log.Errorf("could not delete item from order: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "could not delete item from order")
	}

	response := dto.Response{
		Status: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Clear an order
// @Description Delete all items from an existing order (requires authorization)
// @Tags orders
// @Accept json
// @Produce json
// @Param orderId path int true "Order ID"
// @Success 200 {object} dto.Response "Order cleared successfully"
// @Failure 400 {object} dto.Response "Invalid order ID"
// @Failure 401 {object} dto.Response "Unauthorized"
// @Failure 500 {object} dto.Response "Internal server error"
// @Router /v1/orders/{orderId} [delete]
// @Security BearerAuth
func (s *ordersService) ClearOrder(ctx *fiber.Ctx) error {
	orderID, err := strconv.Atoi(ctx.Params("orderId"))
	if err != nil {
		s.log.Errorw("failed to convert order ID to integer", "error", err)
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	err = s.repo.ClearOrder(ctx.Context(), int64(orderID))
	if err != nil {
		s.log.Errorf("could not clear order: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "could not clear order")
	}

	response := dto.Response{
		Status: "success",
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}
