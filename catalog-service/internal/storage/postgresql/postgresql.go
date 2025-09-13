package postgresql

import (
	"catalog-service/internal/config"
	"catalog-service/internal/storage/dberr"
	"catalog-service/internal/storage/models"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

const (
	insertProduct  = `INSERT INTO public.products (name, price, description) VALUES ($1, $2, $3) RETURNING id`
	getAllProducts = `SELECT name, description, price FROM public.products`
	getProduct     = `SELECT name, price, description FROM public.products WHERE id = $1`
	updateProduct  = `UPDATE public.products SET name = $1, description = $2, price = $3 WHERE id = $4`
	deleteProduct  = `DELETE FROM public.products WHERE id = $1`
)

type CatalogRepository interface {
	CreateProduct(ctx context.Context, product models.Product) (int64, error)
	GetProducts(ctx context.Context) ([]models.Product, error)
	GetProduct(ctx context.Context, id int64) (*models.Product, error)
	UpdateProduct(ctx context.Context, product models.Product) error
	DeleteProduct(ctx context.Context, id int64) error
}

type catalogRepository struct {
	pool *pgxpool.Pool
}

func NewCatalogRepository(ctx context.Context, cfg config.PostgreSQL) (CatalogRepository, error) {
	dsn := fmt.Sprintf(`user=%s password=%s host=%s port=%d dbname=%s sslmode=%s 
        pool_max_conns=%d pool_max_conn_lifetime=%s pool_max_conn_idle_time=%s`,
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
		cfg.PoolMaxConns,
		cfg.PoolMaxConnLifetime.String(),
		cfg.PoolMaxConnIdleTime.String(),
	)

	conf, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse config")
	}

	// Оптимизация выполнения запросов (кеширование запросов)
	conf.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe

	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create PostgreSQL connection pool")
	}

	return &catalogRepository{pool}, nil
}

func (c *catalogRepository) CreateProduct(ctx context.Context, product models.Product) (int64, error) {
	var productId int64
	err := c.pool.QueryRow(ctx, insertProduct, product.Name, product.Price, product.Description).Scan(&productId)
	if err != nil {
		return -1, err
	}
	return productId, nil
}

func (c *catalogRepository) GetProducts(ctx context.Context) ([]models.Product, error) {
	var products []models.Product

	rows, err := c.pool.Query(ctx, getAllProducts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []models.Product{}, dberr.ErrListProductsEmpty
		}
		return []models.Product{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var product models.Product
		if err = rows.Scan(&product.Name, &product.Description, &product.Price); err != nil {
			return []models.Product{}, err
		}
		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		return []models.Product{}, err
	}

	return products, nil
}

func (c *catalogRepository) GetProduct(ctx context.Context, id int64) (*models.Product, error) {
	var product models.Product
	err := c.pool.QueryRow(ctx, getProduct, id).Scan(&product.Name, &product.Price, &product.Description)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.Product{}, dberr.ErrProductDoesNotExist
		}
		return &models.Product{}, err
	}
	return &product, nil
}

func (c *catalogRepository) UpdateProduct(ctx context.Context, product models.Product) error {
	res, err := c.pool.Exec(ctx, updateProduct, product.Name, product.Description, product.Price, product.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dberr.ErrProductDoesNotExist
		}
		return err
	}

	if res.RowsAffected() == 0 {
		return dberr.ErrProductDoesNotExist
	}

	return nil
}

func (c *catalogRepository) DeleteProduct(ctx context.Context, id int64) error {
	_, err := c.pool.Exec(ctx, deleteProduct, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dberr.ErrProductDoesNotExist
		}
		return err
	}
	return nil
}
