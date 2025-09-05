package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"wbmicrotw/internal/entity"
	mockentity "wbmicrotw/internal/mocks/entity"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createValidOrder(uid string) *entity.Order {
	return &entity.Order{
		OrderUID:        uid,
		TrackNumber:     "TRACK123",
		Entry:           "WB",
		CustomerID:      "CUSTOMER456",
		DeliveryService: "WB",
		ShardKey:        "shard1",
		SmID:            1,
		DateCreated:     time.Now(),
		OofShard:        "oofshard1",
		Delivery: entity.Delivery{
			Name:    "JohnDoe",
			Phone:   "+1234567890",
			Zip:     "12345",
			City:    "NewYork",
			Address: "123MainSt",
			Region:  "NY",
		},
		Payment: entity.Payment{
			Transaction: "TRANSACTION123",
			Currency:    "USD",
			Provider:    "wb",
			Amount:      100,
			PaymentDT:   time.Now().Unix(),
			Bank:        "bank",
		},
		Items: []entity.Item{
			{
				ChrtID:      1,
				TrackNumber: "TRACK123",
				Price:       100,
				Rid:         "RID123",
				Name:        "Item1",
				Sale:        0,
				Size:        "M",
				TotalPrice:  100,
				NmID:        1,
				Brand:       "Brand",
				Status:      0,
			},
		},
	}
}

func TestOrderService_Upsert(t *testing.T) {
	ctx := context.Background()

	t.Run("успешное сохранение заказа", func(t *testing.T) {
		validOrder := createValidOrder("ORDER123")

		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		repoMock.On("Save", ctx, validOrder).Return(nil).Once()
		cacheMock.On("Set", validOrder.OrderUID, validOrder).Once()

		svc := NewOrderService(repoMock, cacheMock)

		err := svc.Upsert(ctx, validOrder)

		require.NoError(t, err)
	})

	t.Run("ошибка валидации заказа", func(t *testing.T) {
		invalidOrder := &entity.Order{
			CustomerID: "CUSTOMER456",
		}

		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		svc := NewOrderService(repoMock, cacheMock)

		err := svc.Upsert(ctx, invalidOrder)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "order_uid is required")
	})

	t.Run("ошибка сохранения в репозитории", func(t *testing.T) {
		expectedErr := errors.New("database error")
		validOrder := createValidOrder("ORDER123")

		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		repoMock.On("Save", ctx, validOrder).Return(expectedErr).Once()

		svc := NewOrderService(repoMock, cacheMock)

		err := svc.Upsert(ctx, validOrder)

		require.Error(t, err)
		assert.EqualError(t, err, expectedErr.Error())
	})
}

func TestOrderService_GetByID(t *testing.T) {
	ctx := context.Background()
	orderID := "ORDER123"
	validOrder := createValidOrder(orderID)

	t.Run("заказ найден в кэше", func(t *testing.T) {
		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		cacheMock.On("Get", orderID).Return(validOrder, true).Once()

		svc := NewOrderService(repoMock, cacheMock)

		result, err := svc.GetByID(ctx, orderID)

		require.NoError(t, err)
		assert.Equal(t, validOrder, result)
	})

	t.Run("заказ не найден в кэше, но найден в репозитории", func(t *testing.T) {
		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		cacheMock.On("Get", orderID).Return(nil, false).Once()
		repoMock.On("GetByID", ctx, orderID).Return(validOrder, nil).Once()
		cacheMock.On("Set", orderID, validOrder).Once()

		svc := NewOrderService(repoMock, cacheMock)

		result, err := svc.GetByID(ctx, orderID)

		require.NoError(t, err)
		assert.Equal(t, validOrder, result)
	})

	t.Run("заказ не найден ни в кэше, ни в репозитории", func(t *testing.T) {
		expectedErr := errors.New("not found")

		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		cacheMock.On("Get", orderID).Return(nil, false).Once()
		repoMock.On("GetByID", ctx, orderID).Return(nil, expectedErr).Once()

		svc := NewOrderService(repoMock, cacheMock)

		result, err := svc.GetByID(ctx, orderID)

		require.Error(t, err)
		assert.EqualError(t, err, expectedErr.Error())
		assert.Nil(t, result)
	})
}

func TestOrderService_WarmUp(t *testing.T) {
	ctx := context.Background()
	limit := 10
	orders := []*entity.Order{
		createValidOrder("ORDER1"),
		createValidOrder("ORDER2"),
	}
	expectedMap := map[string]*entity.Order{
		"ORDER1": orders[0],
		"ORDER2": orders[1],
	}

	t.Run("успешное заполнение кэша", func(t *testing.T) {
		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		repoMock.On("GetRecentOrders", ctx, limit).Return(orders, nil).Once()
		cacheMock.On("WarmUp", expectedMap).Once()

		svc := NewOrderService(repoMock, cacheMock)

		err := svc.WarmUp(ctx, limit)

		require.NoError(t, err)
	})

	t.Run("ошибка получения заказов из репозитория", func(t *testing.T) {
		expectedErr := errors.New("database error")

		repoMock := mockentity.NewOrderRepository(t)
		cacheMock := mockentity.NewCache(t)

		repoMock.On("GetRecentOrders", ctx, limit).Return(nil, expectedErr).Once()

		svc := NewOrderService(repoMock, cacheMock)

		err := svc.WarmUp(ctx, limit)

		require.Error(t, err)
		assert.EqualError(t, err, expectedErr.Error())
	})
}
