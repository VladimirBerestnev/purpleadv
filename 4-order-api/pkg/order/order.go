package order

type OrderRequest struct {
	UserId   uint   `json:"user_id"`
	Products []uint `json:"products" validate:"required,min=1"`
}
