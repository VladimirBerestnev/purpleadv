package order

import (
	"order-api/pkg/db"
	"order-api/pkg/models"
	"order-api/pkg/user"
)

type OrderRepository struct {
	Db *db.Db
}

func NewOrderRepository(db *db.Db) *OrderRepository {
	return &OrderRepository{
		Db: db,
	}
}

func (repo *OrderRepository) GetByPhone(phone string) (*user.User, error) {
	var user user.User
	result := repo.Db.DB.First(&user, "phone = ?", phone)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (repo *OrderRepository) CreateOrder(order *models.Order) (*models.Order, error) {
	result := repo.Db.DB.Create(order)
	if result.Error != nil {
		return nil, result.Error
	}
	return order, nil
}

func (repo *OrderRepository) GetById(userId uint, orderId uint64) (*models.Order, error) {
	var order models.Order
	result := repo.Db.DB.Preload("Products").Where("id = ? AND user_id = ?", orderId, userId).First(&order)
	if result.Error != nil {
		return nil, result.Error
	}
	return &order, nil
}

func (repo *OrderRepository) GetOrders(userId uint) ([]models.Order, error) {
	var orders []models.Order

	result := repo.Db.DB.Preload("Products").Where("user_id = ?", userId).Find(&orders)
	if result.Error != nil {
		return nil, result.Error
	}
	return orders, nil
}

func (repo *OrderRepository) GetProducts(ids []uint) ([]models.Product, error) {
	var products []models.Product

	result := repo.Db.DB.Find(&products, ids)
	if result.Error != nil {
		return nil, result.Error
	}
	return products, nil
}
