package dberr

import "github.com/pkg/errors"

var (
	ErrProductDoesNotExist = errors.New("product does not exist")
	ErrListProductsEmpty   = errors.New("list products empty")
)
