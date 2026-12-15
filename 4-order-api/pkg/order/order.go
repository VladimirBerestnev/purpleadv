package order

import "order-api/pkg/models"

type OrderRequest struct {
	UserId   uint             `json:"user_id"`
	Products []models.Product `json:"products" validate:"required"`
}
