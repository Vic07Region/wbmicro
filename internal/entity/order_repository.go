package entity

import "context"

type OrderRepository interface {
	Save(ctx context.Context, o *Order) error
	GetByID(ctx context.Context, id string) (*Order, error)
	GetRecentOrders(ctx context.Context, limit int) ([]*Order, error)
}
