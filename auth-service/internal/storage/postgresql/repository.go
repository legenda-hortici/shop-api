package postgresql

import (
	"auth-service/internal/config"
	"auth-service/internal/storage/models"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

//CREATE TABLE users (
//	id SERIAL PRIMARY KEY,
//	username VARCHAR(50) UNIQUE NOT NULL,
//	password_hash VARCHAR(255) NOT NULL,
//	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
//	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
//);
//
//
//CREATE TABLE refresh_tokens (
//	id SERIAL PRIMARY KEY,
//	user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
//	token TEXT NOT NULL,
//	expires_at TIMESTAMP NOT NULL,
//	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
//);

const (
	createUserQuery    = `INSERT INTO users (username, password_hash) Values ($1, $2) RETURNING id`
	insertRefreshToken = `INSERT INTO refresh_tokens (token, expires_at, user_id) VALUES ($1, $2, $3)`
	getUserQuery       = `SELECT id, username, password_hash FROM users WHERE username = $1`
	getRefreshToken    = `SELECT expires_at, user_id FROM refresh_tokens WHERE token = $1`
	deleteRefreshToken = `DELETE FROM refresh_tokens WHERE token = $1`
)

type Repository interface {
	CreateUser(ctx context.Context, user models.User) (int64, error)
	GetUser(ctx context.Context, username string) (*models.User, error)
	SaveRefreshToken(ctx context.Context, token models.RefreshTokens) error
	GetRefreshToken(ctx context.Context, refreshToken string) (*models.RefreshTokens, error)
	DeleteRefreshToken(ctx context.Context, token string) error
}

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(ctx context.Context, cfg config.PostgreSQL) (Repository, error) {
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

	return &repository{pool}, nil
}

func (r *repository) CreateUser(ctx context.Context, user models.User) (int64, error) {
	var userID int64
	err := r.pool.QueryRow(ctx, createUserQuery, user.Username, user.HashPass).Scan(&userID)
	if err != nil {
		return -1, errors.Wrap(err, "failed to create user")
	}
	return userID, nil
}

func (r *repository) GetUser(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := r.pool.QueryRow(ctx, getUserQuery, username).Scan(
		&user.ID,
		&user.Username,
		&user.HashPass,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get user")
	}
	return &user, nil
}

func (r *repository) SaveRefreshToken(ctx context.Context, token models.RefreshTokens) error {
	_, err := r.pool.Exec(ctx, insertRefreshToken, token.Token, token.ExpiresAt, token.UserID)
	if err != nil {
		return errors.Wrap(err, "failed to save refresh token")
	}
	return nil
}

func (r *repository) GetRefreshToken(ctx context.Context, token string) (*models.RefreshTokens, error) {
	var refreshToken models.RefreshTokens
	err := r.pool.QueryRow(ctx, getRefreshToken, token).Scan(&refreshToken.ExpiresAt, &refreshToken.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get refresh token")
	}
	return &refreshToken, nil
}

func (r *repository) DeleteRefreshToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, deleteRefreshToken, token)
	if err != nil {
		return errors.Wrap(err, "failed to delete refresh token")
	}
	return nil
}
