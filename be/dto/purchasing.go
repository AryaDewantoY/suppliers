package dto

type PurchasingItemRequest struct {
	ItemID uint `json:"item_id" validate:"required"`
	Qty    int  `json:"qty" validate:"gt=0"`
}

type CreatePurchasingRequest struct {
	SupplierID uint                    `json:"supplier_id" validate:"required"`
	Items      []PurchasingItemRequest `json:"items" validate:"required,dive"`
}

type PurchasingDetailResponse struct {
	ItemID   uint   `json:"item_id"`
	ItemName string `json:"item_name"`
	Qty      int    `json:"qty"`
	SubTotal int64  `json:"sub_total"`
}

type PurchasingResponse struct {
	ID         uint                       `json:"id"`
	Date       string                     `json:"date"`
	Supplier   string                     `json:"supplier"`
	User       string                     `json:"user"`
	GrandTotal int64                      `json:"grand_total"`
	Details    []PurchasingDetailResponse `json:"details"`
}
