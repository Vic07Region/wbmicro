package entity

import "context"

type EventConsumer interface {
	Run(ctx context.Context) error
	Close() error
}
