package models

type OrderNotification struct {
	OrderID     string `json:"order_id"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
	SellerID    string `json:"seller_id"`
	CustomerID  string `json:"customer_id"`
}
