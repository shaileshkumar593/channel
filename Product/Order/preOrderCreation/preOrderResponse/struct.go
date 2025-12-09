package preOrderResponse

// PreOrderResponse represents the pre-order creation response body
type PreOrderResponse struct {
	Header ResponseHeader `json:"header" binding:"required"`
	Body   ResponseBody   `json:"body"`
}

// ResponseHeader represents the response header
type ResponseHeader struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}

// ResponseBody represents the response body
type ResponseBody struct {
	OtaOrderID      string         `json:"otaOrderId"`
	SupplierOrderID string         `json:"supplierOrderId"`
	Items           []ResponseItem `json:"items"`
}

// ResponseItem represents a response item object
type ResponseItem struct {
	PLU        string      `json:"PLU"`
	Inventorys []Inventory `json:"inventorys,omitempty"`
}

// Inventory represents an inventory object
type Inventory struct {
	UseDate  string `json:"useDate"`
	Quantity int    `json:"quantity"`
}

type SwallowPreOrderResponse struct {
	PLU   map[string]string `json:"PLU"`
	Order interface{}       `json:"order"`
}
