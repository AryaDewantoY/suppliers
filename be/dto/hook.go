package dto

type PurchasingWebhookPayload struct {
	PurchasingID uint   `json:"purchasing_id"`
	SupplierID   uint   `json:"supplier_id"`
	UserID       uint   `json:"user_id"`
	GrandTotal   int64  `json:"grand_total"`
	Items        []Item `json:"items"`
}

type Item struct {
	ItemID   uint  `json:"item_id"`
	Qty      int   `json:"qty"`
	SubTotal int64 `json:"sub_total"`
}
