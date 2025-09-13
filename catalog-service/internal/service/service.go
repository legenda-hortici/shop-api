package service

import (
	"catalog-service/internal/dto"
	"catalog-service/internal/storage/models"
	"catalog-service/internal/storage/postgresql"
	"catalog-service/pkg/validator"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type CatalogService interface {
	CreateProduct(ctx *fiber.Ctx) error
	GetProducts(ctx *fiber.Ctx) error
	GetProduct(ctx *fiber.Ctx) error
	UpdateProduct(ctx *fiber.Ctx) error
	DeleteProduct(ctx *fiber.Ctx) error
}

type catalogService struct {
	repo postgresql.CatalogRepository
	log  *zap.SugaredLogger
}

func NewCatalogService(repo postgresql.CatalogRepository, log *zap.SugaredLogger) CatalogService {
	return &catalogService{
		repo: repo,
		log:  log,
	}
}

// @Summary Create product
// @Description Create a new product (requires authorization)
// @Tags products
// @Accept json
// @Produce json
// @Param request body CreateProductRequest true "Product info"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Router /v1/products [post]
// @Security BearerAuth
func (c *catalogService) CreateProduct(ctx *fiber.Ctx) error {
	var req CreateProductRequest
	if err := ctx.BodyParser(&req); err != nil {
		c.log.Error("failed to parse request body", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if vErr := validator.ValidateStruct(req); vErr != nil {
		c.log.Error("failed to validate request body", vErr)
		return fiber.NewError(fiber.StatusBadRequest, vErr.Error())
	}

	product := models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
	}

	productId, err := c.repo.CreateProduct(ctx.Context(), product)
	if err != nil {
		c.log.Error("failed to create product", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	response := dto.Response{
		Status: "created",
		Data:   productId,
	}

	return ctx.Status(fiber.StatusCreated).JSON(response)
}

// @Summary Get all products
// @Description Get a list of all products
// @Tags products
// @Accept json
// @Produce json
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Router /v1/products [get]
func (c *catalogService) GetProducts(ctx *fiber.Ctx) error {
	products, err := c.repo.GetProducts(ctx.Context())
	if err != nil {
		c.log.Error("failed to get products", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	response := dto.Response{
		Status: "ok",
		Data:   products,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Get product
// @Description Get product by id
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Router /v1/products/{id} [get]
func (c *catalogService) GetProduct(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		c.log.Error("failed to get product id", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	product, err := c.repo.GetProduct(ctx.Context(), id)
	if err != nil {
		c.log.Error("failed to get product", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	response := dto.Response{
		Status: "ok",
		Data:   product,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Update product
// @Description Update product by id
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body UpdateProductRequest true "Updated product data"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /v1/products/{id} [put]
// @Security BearerAuth
func (c *catalogService) UpdateProduct(ctx *fiber.Ctx) error {
	var upd UpdateProductRequest

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		c.log.Error("failed to get product id", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err = ctx.BodyParser(&upd); err != nil {
		c.log.Error("failed to parse request body", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if vErr := validator.ValidateStruct(upd); vErr != nil {
		c.log.Error("failed to validate request body", vErr)
		return fiber.NewError(fiber.StatusBadRequest, vErr.Error())
	}

	product := models.Product{
		ID:          id,
		Name:        upd.Name,
		Description: upd.Description,
		Price:       upd.Price,
	}

	err = c.repo.UpdateProduct(ctx.Context(), product)
	if err != nil {
		c.log.Error("failed to update product", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	response := dto.Response{
		Status: "ok",
		Data:   id,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Delete product
// @Description Delete product by id
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /v1/products/{id} [delete]
// @Security BearerAuth
func (c *catalogService) DeleteProduct(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		c.log.Error("failed to get product id", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	err = c.repo.DeleteProduct(ctx.Context(), id)
	if err != nil {
		c.log.Error("failed to delete product", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	response := dto.Response{
		Status: "ok",
		Data:   id,
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}
