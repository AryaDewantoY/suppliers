package dto

type SupplierReportResponse struct {
	SupplierName     string `json:"supplier_name"`
	TotalTransaction int    `json:"total_transaction"`
	TotalAmount      int64  `json:"total_amount"`
}

type ItemReportResponse struct {
	ItemName   string `json:"item_name"`
	TotalQty   int    `json:"total_qty"`
	TotalValue int64  `json:"total_value"`
}

type UserReportResponse struct {
	Username    string `json:"username"`
	TotalOrders int    `json:"total_orders"`
	TotalSpent  int64  `json:"total_spent"`
}
