package postgresql

import (
	"context"
	"fmt"
	"log"
	"orders-service/internal/config"
	"orders-service/internal/storage/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

const (
	addItemToOrder      = `INSERT INTO order_items (order_id, product_id, quantity, price) VALUES ($1, $2, $3, $4);`
	deleteItemFromOrder = `DELETE FROM order_items WHERE id = $1 AND order_id = $2 AND order_id IN (SELECT id FROM orders WHERE status = 'pending');`
	deleteOrder         = `DELETE FROM orders WHERE id = $1;`
	createOrderQuery    = `INSERT INTO orders (user_id, total, status) VALUES ($1, 0, 'pending') RETURNING id`
	updateTotalPrice    = `UPDATE orders SET total = (SELECT COALESCE(SUM(quantity * price), 0) FROM order_items WHERE order_id = $1) WHERE id = $1`
)

type OrdersRepository interface {
	CreateOrderWithItems(ctx context.Context, order models.Order) (int64, error)
	AddItemToOrder(ctx context.Context, item models.OrderItem) error
	DeleteItemFromOrder(ctx context.Context, orderId int64, itemId int64) error
	ClearOrder(ctx context.Context, orderId int64) error
}

type ordersRepository struct {
	pool *pgxpool.Pool
}

func NewOrdersRepository(ctx context.Context, cfg config.PostgreSQL) (OrdersRepository, error) {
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

	return &ordersRepository{pool}, nil
}

func (r ordersRepository) CreateOrderWithItems(ctx context.Context, order models.Order) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return -1, errors.Wrap(err, "failed to start transaction")
	}
	defer func() {
		if rErr := tx.Rollback(ctx); rErr != nil && !errors.Is(rErr, pgx.ErrTxClosed) {
			log.Println("failed to rollback transaction:", rErr)
		}
	}()

	var orderId int64
	err = tx.QueryRow(ctx, createOrderQuery, order.UserID).Scan(&orderId)
	if err != nil {
		return -1, errors.Wrap(err, "failed to create order")
	}

	for _, item := range order.Items {
		_, err = tx.Exec(ctx, addItemToOrder, orderId, item.ProductID, item.Quantity, item.Price)
		if err != nil {
			return -1, errors.Wrap(err, "failed to add item to order")
		}
	}

	_, err = tx.Exec(ctx, updateTotalPrice, orderId)
	if err != nil {
		return -1, errors.Wrap(err, "failed to update total price")
	}

	err = tx.Commit(ctx)
	if err != nil {
		return -1, errors.Wrap(err, "failed to commit transaction")
	}

	return orderId, nil
}

func (r *ordersRepository) AddItemToOrder(ctx context.Context, item models.OrderItem) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to start transaction")
	}
	defer func() {
		if err = tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Println("failed to rollback transaction:", err)
		}
	}()

	_, err = tx.Exec(ctx, addItemToOrder, item.OrderID, item.ProductID, item.Quantity, item.Price)
	if err != nil {
		return errors.Wrap(err, "failed to add item to order")
	}

	_, err = tx.Exec(ctx, updateTotalPrice, item.OrderID)
	if err != nil {
		return errors.Wrap(err, "failed to update total price")
	}

	err = tx.Commit(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

func (r *ordersRepository) DeleteItemFromOrder(ctx context.Context, orderId int64, itemId int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to start transaction")
	}
	defer func() {
		if err = tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Println("failed to rollback transaction:", err)
		}
	}()

	_, err = tx.Exec(ctx, deleteItemFromOrder, itemId, orderId)
	if err != nil {
		return errors.Wrap(err, "failed to delete item from order")
	}

	_, err = tx.Exec(ctx, updateTotalPrice, orderId)
	if err != nil {
		return errors.Wrap(err, "failed to update total price")
	}

	err = tx.Commit(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

func (r *ordersRepository) ClearOrder(ctx context.Context, orderId int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to start transaction")
	}
	defer func() {
		if err = tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Println("failed to rollback transaction:", err)
		}
	}()

	_, err = tx.Exec(ctx, deleteOrder, orderId)
	if err != nil {
		return errors.Wrap(err, "failed to clear order")
	}

	err = tx.Commit(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}
