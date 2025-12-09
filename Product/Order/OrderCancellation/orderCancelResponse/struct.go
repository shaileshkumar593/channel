package orderCancelResponse

type OrderCancellationResponse struct {
	Header ResponseHeader                `json:"header" binding:"required"`
	Body   OrderCancellationResponseBody `json:"body" binding:"required"`
}

// ResponseHeader defines the structure for the header of the response.
type ResponseHeader struct {
	ResultCode    string `json:"resultCode" binding:"required"`
	ResultMessage string `json:"resultMessage" binding:"required"`
}

// OrderCancellationResponseBody defines the structure for the body of the response.
type OrderCancellationResponseBody struct {
	SupplierConfirmType int                        `json:"supplierConfirmType" binding:"required"`
	Items               []CancellationResponseItem `json:"items,omitempty"`
}

// CancellationResponseItem defines the structure for items in the response body.
type CancellationResponseItem struct {
	ItemID   string                `json:"itemId" binding:"required"`
	Vouchers []CancellationVoucher `json:"vouchers" binding:"required"`
}

// CancellationVoucher defines the structure for vouchers associated with an item.
type CancellationVoucher struct {
	VoucherID string `json:"voucherId" binding:"required"`
}
