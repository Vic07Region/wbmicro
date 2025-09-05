package entity

import (
	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Order struct {
	OrderUID          string    `json:"order_uid" validate:"required,min=5,max=50"`
	TrackNumber       string    `json:"track_number" validate:"omitempty,min=5"`
	Entry             string    `json:"entry" validate:"required"`
	Locale            string    `json:"locale" validate:"omitempty,len=2"`
	InternalSignature string    `json:"internal_signature" validate:"omitempty"`
	CustomerID        string    `json:"customer_id" validate:"required"`
	DeliveryService   string    `json:"delivery_service" validate:"required"`
	ShardKey          string    `json:"shardkey" validate:"required"`
	SmID              int       `json:"sm_id" validate:"required,gte=0"`
	DateCreated       time.Time `json:"date_created" validate:"required"`
	OofShard          string    `json:"oof_shard" validate:"required"`

	Delivery Delivery `json:"delivery" validate:"required"`
	Payment  Payment  `json:"payment" validate:"required"`
	Items    []Item   `json:"items" validate:"required,min=1,dive"`
}

type Delivery struct {
	Name    string `json:"name" validate:"required,min=2"`
	Phone   string `json:"phone" validate:"required,e164"`
	Zip     string `json:"zip" validate:"required"`
	City    string `json:"city" validate:"required"`
	Address string `json:"address" validate:"required"`
	Region  string `json:"region" validate:"required"`
	Email   string `json:"email" validate:"omitempty,email"`
}

type Payment struct {
	Transaction  string `json:"transaction" validate:"required,alphanum"`
	RequestID    string `json:"request_id" validate:"omitempty"`
	Currency     string `json:"currency" validate:"required,oneof=USD EUR RUB KZT"`
	Provider     string `json:"provider" validate:"required"`
	Amount       int64  `json:"amount" validate:"required,gte=0"`
	PaymentDT    int64  `json:"payment_dt" validate:"required,gte=0"`
	Bank         string `json:"bank" validate:"required"`
	DeliveryCost int64  `json:"delivery_cost" validate:"gte=0"`
	GoodsTotal   int64  `json:"goods_total" validate:"gte=0"`
	CustomFee    int64  `json:"custom_fee" validate:"gte=0"`
}

type Item struct {
	ChrtID      int64  `json:"chrt_id" validate:"required,gte=1"`
	TrackNumber string `json:"track_number" validate:"required"`
	Price       int64  `json:"price" validate:"required,gte=0"`
	Rid         string `json:"rid" validate:"required"`
	Name        string `json:"name" validate:"required,min=1"`
	Sale        int    `json:"sale" validate:"gte=0,lte=100"`
	Size        string `json:"size" validate:"required"`
	TotalPrice  int64  `json:"total_price" validate:"required,gte=0"`
	NmID        int64  `json:"nm_id" validate:"required,gte=1"`
	Brand       string `json:"brand" validate:"required"`
	Status      int    `json:"status" validate:"gte=0"`
}

func (o *Order) Validate() error {
	if err := validate.Struct(o); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			for _, fe := range ve {
				switch fe.Field() {
				case "OrderUID":
					return fmt.Errorf("%w: %s", ErrOrderUIDRequired, fe)
				case "Payment.Transaction":
					return fmt.Errorf("%w: %s", ErrPaymentRequired, fe)
				case "Items":
					return fmt.Errorf("%w: %s", ErrItemsRequired, fe)
				}
			}
		}
		return fmt.Errorf("%w: %v", ErrOrderInvalid, err)
	}
	return nil
}

// Валидация вложенных структур

func (d *Delivery) Validate() error {
	return validate.Struct(d)
}

func (p *Payment) Validate() error {
	return validate.Struct(p)
}

func (i *Item) Validate() error {
	return validate.Struct(i)
}
