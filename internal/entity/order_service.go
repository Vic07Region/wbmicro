package entity

import "context"

type OrderService interface {
	Upsert(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	WarmUp(ctx context.Context, limit int) error
}
