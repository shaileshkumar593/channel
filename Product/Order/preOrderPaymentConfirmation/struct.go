package preOrderPaymentConfirmation

type PrePaymentConfirmationRequest struct {
	SequenceId           string                          `json:"sequenceId" binding:"required"`
	OtaOrderId           string                          `json:"otaOrderId" binding:"required"`
	SupplierOrderId      string                          `json:"supplierOrderId" binding:"required"`
	ConfirmResultCode    string                          `json:"confirmResultCode" binding:"required"`
	ConfirmResultMessage string                          `json:"confirmResultMessage" binding:"required"`
	VoucherSender        int                             `json:"voucherSender" binding:"required"`
	Vouchers             []PrePaymentConfirmationVoucher `json:"vouchers"`
	OrderExtendMessage   string                          `json:"orderExtendMessage"`
	Items                []PrePaymentConfirmationItem    `json:"items"`
}

type PrePaymentConfirmationVoucher struct {
	ItemId          string `json:"itemId"`
	VoucherId       string `json:"voucherId"`
	VoucherType     int    `json:"voucherType" binding:"required"`
	VoucherCode     string `json:"voucherCode"`
	VoucherData     string `json:"voucherData"`
	VoucherSeatInfo string `json:"voucherSeatInfo"`
}

type PrePaymentConfirmationItem struct {
	ItemId               string                                   `json:"itemId" binding:"required"`
	IsCredentialVouchers int                                      `json:"isCredentialVouchers" binding:"required"`
	PassengerVouchers    []PrePaymentConfirmationPassengerVoucher `json:"passengerVouchers"`
	Inventorys           []PrePaymentConfirmationInventory        `json:"inventorys"`
}

type PrePaymentConfirmationPassengerVoucher struct {
	PassengerId string `json:"passengerId" binding:"required"`
	VoucherId   string `json:"voucherId" binding:"required"`
}

type PrePaymentConfirmationInventory struct {
	UseDate  string `json:"useDate" binding:"required"`
	Quantity int    `json:"quantity" binding:"required"`
}
