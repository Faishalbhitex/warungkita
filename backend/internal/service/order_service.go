package service

import (
	"errors"
	"warungkita/internal/models"
	"warungkita/internal/repository"

	"github.com/google/uuid"
)

//@service:order-interface-begin
type OrderService interface {
	CreateOrder(userID uuid.UUID, items []OrderItemRequest, shippingInfo ShippingInfo, notes string) (*models.Order, error)
	GetOrder(id uuid.UUID) (*models.Order, error)
	GetUserOrders(userID uuid.UUID, limit, offset int) ([]models.Order, int64, error)
	GetAllOrders(limit, offset int) ([]models.Order, int64, error)
	UpdateOrderStatus(id uuid.UUID, status models.OrderStatus) error
	CancelOrder(id uuid.UUID, userID uuid.UUID) error
	GetOrderStats() (map[string]interface{}, error)
}

type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type ShippingInfo struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	City    string `json:"city"`
	Postal  string `json:"postal"`
}
//@service:order-interface-end

//@service:order-implementation-begin
type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) CreateOrder(userID uuid.UUID, items []OrderItemRequest, shippingInfo ShippingInfo, notes string) (*models.Order, error) {
	if len(items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	// Validate shipping info
	if shippingInfo.Name == "" || shippingInfo.Phone == "" || shippingInfo.Address == "" {
		return nil, errors.New("shipping information is incomplete")
	}

	var orderItems []models.OrderItem
	var totalAmount float64

	// Process order items
	for _, item := range items {
		if item.Quantity <= 0 {
			return nil, errors.New("quantity must be greater than 0")
		}

		// Get product
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found: " + item.ProductID.String())
		}

		// Check stock
		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		// Check if product is available
		if !product.IsAvailable() {
			return nil, errors.New("product not available: " + product.Name)
		}

		// Create order item
		orderItem := models.OrderItem{
			ProductID: product.ID,
			Quantity:  item.Quantity,
			Price:     product.Price,
			Subtotal:  float64(item.Quantity) * product.Price,
		}

		orderItems = append(orderItems, orderItem)
		totalAmount += orderItem.Subtotal

		// Reduce stock
		if err := s.productRepo.UpdateStock(product.ID, -item.Quantity); err != nil {
			return nil, errors.New("failed to update stock")
		}
	}

	// Create order
	order := &models.Order{
		UserID:          userID,
		Status:          models.StatusPending,
		TotalAmount:     totalAmount,
		ShippingCost:    0, // TODO: Calculate shipping cost
		ShippingName:    shippingInfo.Name,
		ShippingPhone:   shippingInfo.Phone,
		ShippingAddress: shippingInfo.Address,
		ShippingCity:    shippingInfo.City,
		ShippingPostal:  shippingInfo.Postal,
		Notes:           notes,
		OrderItems:      orderItems,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, errors.New("failed to create order")
	}

	return order, nil
}

func (s *orderService) GetOrder(id uuid.UUID) (*models.Order, error) {
	return s.orderRepo.FindByID(id)
}

func (s *orderService) GetUserOrders(userID uuid.UUID, limit, offset int) ([]models.Order, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	return s.orderRepo.FindByUserID(userID, limit, offset)
}

func (s *orderService) GetAllOrders(limit, offset int) ([]models.Order, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	
	return s.orderRepo.List(limit, offset)
}

func (s *orderService) UpdateOrderStatus(id uuid.UUID, status models.OrderStatus) error {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	// Validate status transition
	if order.Status == models.StatusCancelled {
		return errors.New("cannot update cancelled order")
	}

	return s.orderRepo.UpdateStatus(id, status)
}

func (s *orderService) CancelOrder(id uuid.UUID, userID uuid.UUID) error {
	order, err := s.orderRepo.FindByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	if order.UserID != userID {
		return errors.New("unauthorized to cancel this order")
	}

	if order.Status != models.StatusPending {
		return errors.New("only pending orders can be cancelled")
	}

	// Restore stock
	for _, item := range order.OrderItems {
		if err := s.productRepo.UpdateStock(item.ProductID, item.Quantity); err != nil {
			return errors.New("failed to restore stock")
		}
	}

	return s.orderRepo.UpdateStatus(id, models.StatusCancelled)
}

func (s *orderService) GetOrderStats() (map[string]interface{}, error) {
	return s.orderRepo.GetStats()
}
//@service:order-implementation-end
