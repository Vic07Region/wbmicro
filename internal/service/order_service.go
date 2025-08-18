package service

import (
	"context"
	"wbmicrotw/internal/entity"
)

type OrderService struct {
	repo  entity.OrderRepository
	cache Cache
}

type Cache interface {
	Get(string) (*entity.Order, bool)
	Set(string, *entity.Order)
	WarmUp(map[string]*entity.Order)
}

func NewOrderService(repo entity.OrderRepository, cache Cache) *OrderService {
	return &OrderService{repo: repo, cache: cache}
}

func (s *OrderService) Upsert(ctx context.Context, o *entity.Order) error {
	if err := o.Validate(); err != nil {
		return err
	}
	if err := s.repo.Save(ctx, o); err != nil {
		return err
	}
	s.cache.Set(o.OrderUID, o)
	return nil
}

func (s *OrderService) GetByID(ctx context.Context, id string) (*entity.Order, error) {
	if v, ok := s.cache.Get(id); ok {
		return v, nil
	}
	o, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.cache.Set(id, o)
	return o, nil
}

func (s *OrderService) WarmUp(ctx context.Context, limit int) error {
	orders, err := s.repo.GetRecentOrders(ctx, limit)
	if err != nil {
		return err
	}
	m := make(map[string]*entity.Order, len(orders))
	for _, o := range orders {
		m[o.OrderUID] = o
	}
	s.cache.WarmUp(m)
	return nil
}
