package entity

import "errors"

var (
	ErrOrderInvalid     = errors.New("order validation failed")
	ErrOrderUIDRequired = errors.New("order_uid is required")
	ErrPaymentRequired  = errors.New("payment.transaction is required")
	ErrItemsRequired    = errors.New("at least one item is required")
)
