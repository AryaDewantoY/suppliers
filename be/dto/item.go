package dto

type ItemRequest struct {
	Name  string `json:"name" validate:"required"`
	Stock int    `json:"stock" validate:"gte=0"`
	Price int64  `json:"price" validate:"gte=0"`
}

type ItemResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Stock int    `json:"stock"`
	Price int64  `json:"price"`
}
