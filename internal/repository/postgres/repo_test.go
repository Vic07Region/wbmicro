package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"wbmicrotw/internal/entity"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	dsn := "postgres://postgres:postgres@localhost:5432/wbmicro?sslmode=disable"

	var err error
	testPool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		panic("failed to connect to test DB: " + err.Error())
	}

	_, err = testPool.Exec(ctx, `
		TRUNCATE TABLE items, payments, deliveries, orders RESTART IDENTITY CASCADE;
	`)
	if err != nil {
		panic("failed to truncate test tables: " + err.Error())
	}

	code := m.Run()

	testPool.Close()

	os.Exit(code)
}

func newRepo() *Repo {
	return NewRepo(testPool, 2*time.Second)
}

func TestRepo_SaveAndGetByID(t *testing.T) {
	ctx := context.Background()
	repo := newRepo()

	order := &entity.Order{
		OrderUID:        "ord123",
		TrackNumber:     "tr456",
		Entry:           "web",
		Locale:          "ru",
		CustomerID:      "cust1",
		DeliveryService: "cdek",
		SmID:            99,
		DateCreated:     time.Now(),
		Delivery: entity.Delivery{
			Name:    "Иван",
			Phone:   "+77771234567",
			City:    "Алматы",
			Address: "ул. Абая, 10",
		},
		Payment: entity.Payment{
			Transaction:  "trx001",
			Currency:     "KZT",
			Provider:     "visa",
			Amount:       1000,
			PaymentDT:    123456789,
			DeliveryCost: 500,
			GoodsTotal:   500,
		},
		Items: []entity.Item{
			{
				ChrtID: 1, TrackNumber: "tr456", Price: 500, Rid: "rid-001",
				Name: "Товар 1", TotalPrice: 500, NmID: 1001, Status: 1,
			},
			{
				ChrtID: 2, TrackNumber: "tr456", Price: 500, Rid: "rid-002",
				Name: "Товар 2", TotalPrice: 500, NmID: 1002, Status: 1,
			},
			{
				ChrtID: 3, TrackNumber: "tr456", Price: 500, Rid: "rid-003",
				Name: "Товар 3", TotalPrice: 500, NmID: 1003, Status: 1,
			},
			{
				ChrtID: 4, TrackNumber: "tr456", Price: 500, Rid: "rid-004",
				Name: "Товар 4", TotalPrice: 500, NmID: 1004, Status: 1,
			},
		},
	}

	err := repo.Save(ctx, order)
	require.NoError(t, err)

	got, err := repo.GetByID(ctx, "ord123")
	require.NoError(t, err)
	require.Equal(t, order.OrderUID, got.OrderUID)
	require.Equal(t, order.Payment.Amount, got.Payment.Amount)
	require.Len(t, got.Items, 4)
	require.Equal(t, "Товар 1", got.Items[0].Name)
}

func TestRepo_GetRecentOrders(t *testing.T) {
	ctx := context.Background()
	repo := newRepo()

	orders, err := repo.GetRecentOrders(ctx, 10)
	require.NoError(t, err)
	require.NotEmpty(t, orders)
	require.Equal(t, "ord123", orders[0].OrderUID)
}

func TestRepo_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := newRepo()

	got, err := repo.GetByID(ctx, "no-such-id")
	require.Error(t, err)
	require.Nil(t, got)
}
func TestRepo_Save_Duplicate_Upsert(t *testing.T) {
	ctx := context.Background()
	repo := newRepo()

	order := &entity.Order{
		OrderUID:        "dup123",
		TrackNumber:     "trkdup1",
		Entry:           "web",
		Locale:          "ru",
		CustomerID:      "custX",
		DeliveryService: "dpd",
		SmID:            1,
		DateCreated:     time.Now().Add(-1 * time.Minute),
		Delivery: entity.Delivery{
			Name:    "Duplicate",
			Phone:   "000",
			Zip:     "01001",
			City:    "City",
			Address: "Addr",
		},
		Payment: entity.Payment{
			Transaction:  "trxdup1",
			Currency:     "KZT",
			Provider:     "visa",
			Amount:       10,
			PaymentDT:    111,
			DeliveryCost: 1,
			GoodsTotal:   9,
		},
		Items: []entity.Item{
			{
				ChrtID: 1, TrackNumber: "trkdup1", Price: 9, Rid: "rid-dup-1",
				Name: "item-1", Sale: 0, Size: "", TotalPrice: 9, NmID: 1001, Brand: "b", Status: 1,
			},
		},
	}
	require.NoError(t, repo.Save(ctx, order))

	order.TrackNumber = "trkdup2"
	order.Payment.Transaction = "trxdup2"
	order.Items = []entity.Item{
		{
			ChrtID: 2, TrackNumber: "trkdup2", Price: 20, Rid: "rid-dup-2",
			Name: "item-2", Sale: 0, Size: "", TotalPrice: 20, NmID: 2002, Brand: "b2", Status: 1,
		},
	}
	require.NoError(t, repo.Save(ctx, order))

	got, err := repo.GetByID(ctx, "dup123")
	require.NoError(t, err)
	require.Equal(t, "trkdup2", got.TrackNumber)
	require.Equal(t, "trxdup2", got.Payment.Transaction)

	require.Len(t, got.Items, 1)
	require.Equal(t, "item-2", got.Items[0].Name)
	require.EqualValues(t, 20, got.Items[0].Price)
}

func TestRepo_Save_OrderWithoutItems_ShouldFail(t *testing.T) {
	ctx := context.Background()
	repo := newRepo()

	order := &entity.Order{
		OrderUID:        "ord-no-items",
		TrackNumber:     "trk-no-items",
		Entry:           "mobile",
		Locale:          "ru",
		CustomerID:      "cust2",
		DeliveryService: "cdek",
		SmID:            2,
		DateCreated:     time.Now(),
		Delivery: entity.Delivery{
			Name:    "Empty Items",
			Phone:   "+7777000000",
			Zip:     "01002",
			City:    "Astana",
			Address: "ул. Сарыарка, 1",
		},
		Payment: entity.Payment{
			Transaction:  "trx-no-items",
			Currency:     "KZT",
			Provider:     "mastercard",
			Amount:       200,
			PaymentDT:    222,
			DeliveryCost: 50,
			GoodsTotal:   150,
		},
		Items: []entity.Item{},
	}

	err := repo.Save(ctx, order)
	require.Error(t, err)
}
