package cancel

// SwallowCancelResponse represents the response body
type SwallowCancelResponse struct {
	Body        CancelBody `json:"body"`
	Collection  bool       `json:"collection"`
	ContentType string     `json:"contentType"`
	Page        PageInfo   `json:"page"`
	TraceID     string     `json:"traceId"`
}

// CancelBody contains cancellation details
type CancelBody struct {
	CancelFailReasonCode string `json:"cancelFailReasonCode"`
	CancelStatusCode     string `json:"cancelStatusCode"`
	OrderID              int    `json:"orderId"`
	PartnerOrderID       string `json:"partnerOrderId"`
	ErrorCode            string `json:"errorCode,omitempty"`
	ErrorMessage         string `json:"errorMessage,omitempty"`
}

// PageInfo contains pagination details
type PageInfo struct {
	Number            int `json:"number"`
	Size              int `json:"size"`
	TotalElementCount int `json:"totalElementCount"`
	TotalPageCount    int `json:"totalPageCount"`
}
