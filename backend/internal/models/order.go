package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

//@models:order-begin
type OrderStatus string

const (
	StatusPending    OrderStatus = "pending"
	StatusPaid       OrderStatus = "paid"
	StatusProcessing OrderStatus = "processing"
	StatusShipped    OrderStatus = "shipped"
	StatusDelivered  OrderStatus = "delivered"
	StatusCancelled  OrderStatus = "cancelled"
)

type Order struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	UserID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderNumber   string         `gorm:"uniqueIndex;not null" json:"order_number"`
	Status        OrderStatus    `gorm:"type:varchar(20);default:'pending'" json:"status"`
	TotalAmount   float64        `gorm:"not null" json:"total_amount"`
	ShippingCost  float64        `gorm:"default:0" json:"shipping_cost"`
	
	// Shipping info
	ShippingName    string `json:"shipping_name"`
	ShippingPhone   string `json:"shipping_phone"`
	ShippingAddress string `gorm:"type:text" json:"shipping_address"`
	ShippingCity    string `json:"shipping_city"`
	ShippingPostal  string `json:"shipping_postal"`
	
	// Payment info
	PaymentMethod string    `json:"payment_method"`
	PaidAt        *time.Time `json:"paid_at"`
	
	Notes         string         `gorm:"type:text" json:"notes"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	
	// Relations
	User       User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	if o.OrderNumber == "" {
		o.OrderNumber = generateOrderNumber()
	}
	return nil
}

func generateOrderNumber() string {
	// Example: ORD-20240521-A8B2C1D4
	return "ORD-" + time.Now().Format("20060102") + "-" + uuid.New().String()[:8]
}
//@models:order-end
