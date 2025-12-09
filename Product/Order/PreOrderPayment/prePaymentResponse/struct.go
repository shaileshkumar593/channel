package prePaymentResponse

type PrePaymentResponse struct {
	Header ResponseHeader `json:"header" binding:"required"`
	Body   ResponseBody   `json:"body"`
}
type ResponseHeader struct {
	ResultCode    string `json:"resultCode"`
	ResultMessage string `json:"resultMessage"`
}
type ResponseBody struct {
	OtaOrderID          string         `json:"otaOrderId" binding:"required"`
	SupplierOrderID     string         `json:"supplierOrderId" binding:"required"`
	SupplierConfirmType int            `json:"supplierConfirmType" binding:"required"`
	VoucherSender       int            `json:"voucherSender" binding:"required"`
	Vouchers            []Voucher      `json:"vouchers"`
	OrderExtendMessage  string         `json:"orderExtendMessage"`
	Items               []ResponseItem `json:"items,omitempty"`
}

// Voucher represents a single voucher item with all the relevant details.
type Voucher struct {
	ItemID    string `json:"itemId"`    // The order item number. Must be returned if it matches the voucher by resource unit.
	VoucherID string `json:"voucherId"` // The unique voucher number. Required when isCredentialVouchers=1.
	// It must be unique within the order and is used for consume orders and cancel orders.
	VoucherType int `json:"voucherType" binding:"required"` // The type of voucher. Required field. Possible values:
	//   1. Ordinary voucher (e.g., ID card, phone number, or order number).
	//   2. Digital code.
	//   3. QR code image (generated from the original string in voucherData).
	//   4. Image (generated from the image data stream in voucherData).
	//   5. PDF Confirmation Form (generated from the PDF data stream in voucherData).
	//   6. Voucher Link (generated from the link in voucherData).
	//   7. Barcode 128 (generated from the string in voucherData).
	//   8. Barcode 417 (generated from the string in voucherData).
	VoucherCode string `json:"voucherCode"` // The voucher number code. Returned when:
	//   - VoucherType = 2: This value will be returned.
	//   - VoucherType = 3/4/5/6/7/8: This value can be returned as an ancillary code.
	VoucherData string `json:"voucherData"` // The voucher data source. Returned based on VoucherType:
	//   - VoucherType = 3: Original string for generating the QR code.
	//   - VoucherType = 4: Picture stream in base64 format.
	//   - VoucherType = 5: PDF document data stream in base64 format.
	//   - VoucherType = 6: Original document link.
	//   - VoucherType = 7: Original string for generating Barcode 128.
	//   - VoucherType = 8: Original string for generating Barcode 417.
	VoucherSeatInfo string `json:"voucherSeatInfo"` // Seat information corresponding to the voucher. Must have a one-to-one relationship.
	// Example: "Row 15, Seat 09".
}

// ResponseItem represents an order line item.
type ResponseItem struct {
	ItemID               string `json:"itemId" binding:"required"`               // Order line item number (required).
	IsCredentialVouchers int    `json:"isCredentialVouchers" binding:"required"` // Indicates if the passenger is related to the voucher:
	//   - 1: Related (If passengers cancel or consume orders, the corresponding voucher will automatically be invalid based on the status of all passengers bound to the voucher).
	//   - 0: Not relevant.
	PassengerVouchers []PassengerVoucher `json:"passengerVouchers"`    // Passenger’s voucher relationship node (required when isCredentialVouchers=1).
	Inventorys        []Inventory        `json:"inventorys,omitempty"` // Remaining stock quantity node.
	// Note: For date-level inventory, the actual inventory quantity for the use date must be returned when stock is insufficient.
}

// PassengerVoucher represents the passenger’s voucher relationship node.
type PassengerVoucher struct {
	PassengerId string `json:"passengerId"`
	VoucherId   string `json:"voucherId"`
	// Fields can be added as needed based on additional details about the passenger-voucher relationship.
	// Placeholder added for extensibility.
}

// Inventory represents the remaining stock quantity for a specific use date.
type Inventory struct {
	UseDate  string `json:"useDate"`  // Valid date in the format "yyyy-MM-dd" (required).
	Quantity int    `json:"quantity"` // Remaining stock quantity for the valid date (required).
}
