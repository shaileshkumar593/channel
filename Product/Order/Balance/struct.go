package Balance

type SupplierBalance struct {
	VendorID int64 `json:"vendorId" binding:"required"`
}
