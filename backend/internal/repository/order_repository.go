package repository

import (
	"errors"
	"warungkita/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

//@repository:order-interface-begin
type OrderRepository interface {
	Create(order *models.Order) error
	FindByID(id uuid.UUID) (*models.Order, error)
	FindByOrderNumber(orderNumber string) (*models.Order, error)
	FindByUserID(userID uuid.UUID, limit, offset int) ([]models.Order, int64, error)
	Update(order *models.Order) error
	UpdateStatus(id uuid.UUID, status models.OrderStatus) error
	List(limit, offset int) ([]models.Order, int64, error)
	GetStats() (map[string]interface{}, error)
}
//@repository:order-interface-end

//@repository:order-implementation-begin
type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) FindByID(id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("OrderItems.Product").
		Preload("User").
		Where("id = ?", id).
		First(&order).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByOrderNumber(orderNumber string) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("OrderItems.Product").
		Preload("User").
		Where("order_number = ?", orderNumber).
		First(&order).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByUserID(userID uuid.UUID, limit, offset int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("OrderItems.Product").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error

	return orders, total, err
}

func (r *orderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}

func (r *orderRepository) UpdateStatus(id uuid.UUID, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

func (r *orderRepository) List(limit, offset int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	if err := r.db.Model(&models.Order{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.Preload("OrderItems.Product").
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error

	return orders, total, err
}

func (r *orderRepository) GetStats() (map[string]interface{}, error) {
    stats := make(map[string]interface{})
    var err error

    // Total orders
    var totalOrders int64
    if err = r.db.Model(&models.Order{}).Count(&totalOrders).Error; err != nil {
        return nil, err
    }
    stats["total_orders"] = totalOrders

    // Total revenue
    var totalRevenue float64
    paidStatuses := []models.OrderStatus{
        models.StatusPaid, 
        models.StatusProcessing, 
        models.StatusShipped, 
        models.StatusDelivered,
    }
    if err = r.db.Model(&models.Order{}).
        Where("status IN ?", paidStatuses).
        Select("COALESCE(SUM(total_amount), 0)").
        Row().Scan(&totalRevenue); err != nil {
        return nil, err
    }
    stats["total_revenue"] = totalRevenue

    // Orders by status
    var statusCounts []struct {
        Status models.OrderStatus
        Count  int64
    }
    if err = r.db.Model(&models.Order{}).
        Select("status, count(*) as count").
        Group("status").
        Scan(&statusCounts).Error; err != nil {
        return nil, err
    }
    
    statusMap := make(map[string]int64)
    for _, sc := range statusCounts {
        statusMap[string(sc.Status)] = sc.Count
    }
    stats["orders_by_status"] = statusMap

    return stats, nil
}
//@repository:order-implementation-end
