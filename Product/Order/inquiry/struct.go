package inquiry

type OrderInquiry struct { // for sandbox only
	SequenceID      string `json:"sequenceId" binding:"required"` // Trip Batch Number in the format yyyyMMdd + 32-bit GUID
	OTAOrderID      string `json:"otaOrderId" binding:"required"` // Trip order number
	SupplierOrderID string `json:"supplierOrderId,omitempty"`     // channel order number, optional
}
