# 1. Используем официальный образ Go для сборки
FROM golang:1.24.5 AS builder

WORKDIR /app
CMD ["go", "run", "./cmd/orders-service/main.go"]
