package postgres

import (
	"context"
	"errors"
	"log"
	"time"

	"wbmicrotw/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool     *pgxpool.Pool
	deadline time.Duration
}

func NewRepo(pool *pgxpool.Pool, deadline time.Duration) *Repo {
	return &Repo{pool: pool, deadline: deadline}
}

func (r *Repo) Save(ctx context.Context, o *entity.Order) error {
	if err := o.Validate(); err != nil {
		return err
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, r.deadline)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rollback failed: %v", err)
		}
	}()
	queryOrder := `
INSERT INTO orders(order_uid, track_number, entry, locale, internal_signature,
                   customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
ON CONFLICT (order_uid) DO UPDATE SET
  track_number=EXCLUDED.track_number,
  entry=EXCLUDED.entry,
  locale=EXCLUDED.locale,
  internal_signature=EXCLUDED.internal_signature,
  customer_id=EXCLUDED.customer_id,
  delivery_service=EXCLUDED.delivery_service,
  shardkey=EXCLUDED.shardkey,
  sm_id=EXCLUDED.sm_id,
  date_created=EXCLUDED.date_created,
  oof_shard=EXCLUDED.oof_shard
`
	if _, err = tx.Exec(ctx, queryOrder, o.OrderUID, o.TrackNumber, o.Entry, o.Locale,
		o.InternalSignature, o.CustomerID, o.DeliveryService,
		o.ShardKey, o.SmID, o.DateCreated.UTC(), o.OofShard); err != nil {
		return err
	}
	queryDelivery := `
INSERT INTO deliveries(order_uid, name, phone, zip, city, address, region, email)
VALUES($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (order_uid) DO UPDATE SET
  name=EXCLUDED.name, phone=EXCLUDED.phone, zip=EXCLUDED.zip, city=EXCLUDED.city,
  address=EXCLUDED.address, region=EXCLUDED.region, email=EXCLUDED.email
`
	if _, err = tx.Exec(ctx, queryDelivery, o.OrderUID, o.Delivery.Name, o.Delivery.Phone, o.Delivery.Zip, o.Delivery.City,
		o.Delivery.Address, o.Delivery.Region, o.Delivery.Email); err != nil {
		return err
	}

	queryPayment := `
	INSERT INTO payments(
	                     order_uid, transaction, request_id, currency, 
	                     provider, amount, payment_dt, bank, delivery_cost, 
	                     goods_total, custom_fee
	                     )
	VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	ON CONFLICT (order_uid) DO UPDATE SET
	  transaction=EXCLUDED.transaction,
	  request_id=EXCLUDED.request_id,
	  currency=EXCLUDED.currency,
	  provider=EXCLUDED.provider,
	  amount=EXCLUDED.amount,
	  payment_dt=EXCLUDED.payment_dt,
	  bank=EXCLUDED.bank,
	  delivery_cost=EXCLUDED.delivery_cost,
	  goods_total=EXCLUDED.goods_total,
	  custom_fee=EXCLUDED.custom_fee
	`
	if _, err = tx.Exec(ctx, queryPayment, o.OrderUID, o.Payment.Transaction, o.Payment.RequestID, o.Payment.Currency,
		o.Payment.Provider, o.Payment.Amount, o.Payment.PaymentDT, o.Payment.Bank,
		o.Payment.DeliveryCost, o.Payment.GoodsTotal, o.Payment.CustomFee); err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, `DELETE FROM items WHERE order_uid=$1`, o.OrderUID); err != nil {
		return err
	}
	if len(o.Items) > 0 {
		rows := make([][]any, 0, len(o.Items))
		for _, it := range o.Items {
			var rid string
			if it.Rid != "" {
				rid = it.Rid
			} else {
				continue
			}
			rows = append(rows, []any{
				o.OrderUID,
				it.ChrtID,
				it.TrackNumber,
				it.Price,
				rid,
				it.Name,
				it.Sale,
				it.Size,
				it.TotalPrice,
				it.NmID,
				it.Brand,
				it.Status,
			})
		}
		_, err = tx.CopyFrom(
			ctx,
			pgx.Identifier{"items"},
			[]string{
				"order_uid", "chrt_id", "track_number", "price", "rid", "name",
				"sale", "size", "total_price", "nm_id", "brand", "status",
			},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repo) GetByID(ctx context.Context, id string) (*entity.Order, error) {
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()
	queryOrder := `
		SELECT
		  o.order_uid, o.track_number, o.entry, o.locale, o.internal_signature,
		  o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
		  d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
		  p.transaction, p.request_id, p.currency, p.provider, p.amount, p.payment_dt,
		  p.bank, p.delivery_cost, p.goods_total, p.custom_fee
		FROM orders o
		JOIN deliveries d ON d.order_uid = o.order_uid
		JOIN payments   p ON p.order_uid = o.order_uid
		WHERE o.order_uid = $1
		`
	row := r.pool.QueryRow(ctx, queryOrder, id)

	var o entity.Order
	err := row.Scan(
		&o.OrderUID, &o.TrackNumber, &o.Entry, &o.Locale, &o.InternalSignature,
		&o.CustomerID, &o.DeliveryService, &o.ShardKey, &o.SmID, &o.DateCreated, &o.OofShard,
		&o.Delivery.Name, &o.Delivery.Phone, &o.Delivery.Zip, &o.Delivery.City,
		&o.Delivery.Address, &o.Delivery.Region, &o.Delivery.Email,
		&o.Payment.Transaction, &o.Payment.RequestID, &o.Payment.Currency,
		&o.Payment.Provider, &o.Payment.Amount, &o.Payment.PaymentDT,
		&o.Payment.Bank, &o.Payment.DeliveryCost, &o.Payment.GoodsTotal, &o.Payment.CustomFee,
	)
	if err != nil {
		return nil, err
	}

	queryItems := `
		SELECT chrt_id, track_number, price, rid, name, sale, size, total_price, nm_id, brand, status
		FROM items WHERE order_uid = $1
		`
	rows, err := r.pool.Query(ctx, queryItems, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	o.Items = make([]entity.Item, 0, 8)
	for rows.Next() {
		var it entity.Item
		if err := rows.Scan(&it.ChrtID, &it.TrackNumber, &it.Price, &it.Rid,
			&it.Name, &it.Sale, &it.Size, &it.TotalPrice, &it.NmID,
			&it.Brand, &it.Status); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &o, nil
}

// GetRecentOrders для прогрева кеша.
func (r *Repo) GetRecentOrders(ctx context.Context, limit int) ([]*entity.Order, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be > 0")
	}
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	ids := make([]string, 0, limit)
	rows, err := r.pool.Query(ctx, `SELECT order_uid FROM orders ORDER BY date_created DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]*entity.Order, 0, len(ids))
	for _, id := range ids {
		o, err := r.GetByID(ctx, id)
		if err != nil {
			// пропуск ошибки для прогрева TODO: подумать над реализацией.
			continue
		}
		out = append(out, o)
	}
	return out, nil
}
