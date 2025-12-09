package OrderCancellationConfirmation

//outgoing request

type CancellationConfirmationRequest struct {
	SequenceID           string                         `json:"sequenceId" binding:"required"`
	OtaOrderID           string                         `json:"otaOrderId" binding:"required"`
	SupplierOrderID      string                         `json:"supplierOrderId" binding:"required"`
	ConfirmResultCode    string                         `json:"confirmResultCode" binding:"required"`
	ConfirmResultMessage string                         `json:"confirmResultMessage" binding:"required"`
	Items                []CancellationConfirmationItem `json:"items" binding:"required"`
}

// CancellationConfirmationItem defines the structure for items in the confirmation request.
type CancellationConfirmationItem struct {
	ItemID   string                `json:"itemId" binding:"required"`
	Vouchers []CancellationVoucher `json:"vouchers,omitempty"`
}

// CancellationVoucher defines the structure for vouchers associated with an item.
type CancellationVoucher struct {
	VoucherID string `json:"voucherId" binding:"required"`
}
