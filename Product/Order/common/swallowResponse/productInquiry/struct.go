package productInquiry

type SwallowProductResponse struct {
	Body []Product `json:"body"`
}
type Product struct {
	ProductID                   int64        `json:"productId"`
	ProductName                 string       `json:"productName"`
	SupplierName                string       `json:"supplierName"`
	ProductVersion              int          `json:"productVersion"`
	ProductInfo                 ProductInfo  `json:"productInfo"`
	Price                       Price        `json:"price"`
	ProductStatusCode           string       `json:"productStatusCode"`
	ProductTypeCode             string       `json:"productTypeCode"`
	SalePeriod                  SalePeriod   `json:"salePeriod"`
	ProductBriefIntroduction    string       `json:"productBriefIntroduction"`
	Variants                    []Variant    `json:"variants"`
	Categories                  []Category   `json:"categories"`
	Regions                     []Region     `json:"regions"`
	Images                      []ImageGroup `json:"images"`
	IsIntegratedVoucher         bool         `json:"isIntegratedVoucher"`
	IsRefundableAfterExpiration bool         `json:"isRefundableAfterExpiration"`
	IsUsed                      bool         `json:"isUsed"`
	PluDetails                  []PluDetails `json:"PluDetails"`
	CreatedAt                   string       `json:"createdAt"`
	UpdatedAt                   string       `json:"updatedAt"`
}

type ProductInfo struct {
	ProductBasicInfo  string     `json:"productBasicInfo"`
	ProductUsageInfo  string     `json:"productUsageInfo"`
	FacilityInfos     []Facility `json:"facilityInfos"`
	NoticeInfo        string     `json:"noticeInfo"`
	ServiceCenterInfo string     `json:"serviceCenterInfo"`
	RefundInfo        string     `json:"refundInfo"`
	VoucherUsageInfo  string     `json:"voucherUsageInfo"`
}

type Facility struct {
	FacilityID                 int64    `json:"facilityId"`
	FacilityName               string   `json:"facilityName"`
	Location                   Location `json:"location"`
	PhoneNumber                string   `json:"phoneNumber"`
	AdministrativeBuildingCode string   `json:"administrativeBuildingCode"`
	IsRepFacility              bool     `json:"isRepFacility"`
	FacilityDetailInfo         string   `json:"facilityDetailInfo"`
}

type Location struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
	Address   string  `json:"address"`
}

type Price struct {
	Currency          string `json:"currency"`
	RetailPrice       int64  `json:"retailPrice"`
	SalePrice         int64  `json:"salePrice"`
	DiscountSalePrice int64  `json:"discountSalePrice"`
	// Present in variant.price; omitted at product.price in sample (kept for completeness)
	CostPrice int64 `json:"costPrice,omitempty"`
}

type SalePeriod struct {
	StartDateTime string `json:"startDateTime"`
	EndDateTime   string `json:"endDateTime"`
	Timezone      string `json:"timezone"`
	Offset        string `json:"offset"`
}

type Variant struct {
	VariantID                           int64               `json:"variantId"`
	ProductID                           int64               `json:"productId"`
	VariantName                         string              `json:"variantName"`
	RefundApprovalTypeCode              string              `json:"refundApprovalTypeCode"`
	QuantityPerPerson                   int                 `json:"quantityPerPerson"`
	QuantityPerPurchase                 int                 `json:"quantityPerPurchase"`
	SortOrder                           int                 `json:"sortOrder"`
	IsRefundableAfterExpiration         bool                `json:"isRefundableAfterExpiration"`
	IsAvailableOnPurchaseDate           bool                `json:"isAvailableOnPurchaseDate"`
	RefundInfo                          string              `json:"refundInfo"`
	IsDisplay                           bool                `json:"isDisplay"`
	OrderExpirationUsageProcessTypeCode string              `json:"orderExpirationUsageProcessTypeCode"`
	OrderExpirationDateTypeCode         string              `json:"orderExpirationDateTypeCode"`
	Price                               Price               `json:"price"`
	Fee                                 Fee                 `json:"fee"`
	SalePeriod                          SalePeriod          `json:"salePeriod"`
	ProductOptionItems                  []ProductOptionItem `json:"productOptionItems"`
	VariantItems                        []VariantItem       `json:"variantItems"`
	VariantStatusCode                   string              `json:"variantStatusCode"`
}

type Fee struct {
	FeeTypeCode      string  `json:"feeTypeCode"`
	RevenueShareRate float64 `json:"revenueShareRate"`
}

type ProductOptionItem struct {
	ProductOptionItemID   int64  `json:"productOptionItemId"`
	ProductOptionItemName string `json:"productOptionItemName"`
	SortOrder             int    `json:"sortOrder"`
}

type VariantItem struct {
	SupplyItemID           int64          `json:"supplyItemId"`
	SupplyItemName         string         `json:"supplyItemName"`
	ValidityPeriodTypeCode string         `json:"validityPeriodTypeCode"`
	ValidityPeriod         ValidityPeriod `json:"validityPeriod"` // appears as {}
	ValidityDays           int            `json:"validityDays"`
	SellerInfoID           string         `json:"sellerInfoId"`
	IsVoucherUsed          bool           `json:"isVoucherUsed"`
	VoucherDisplayTypeCode string         `json:"voucherDisplayTypeCode"`
}

type ValidityPeriod struct {
	// The sample shows {}, keep struct for future extensibility.
	// Add fields here if provider documents them later.
}

type Category struct {
	CategoryCode  string     `json:"categoryCode"`
	CategoryLevel int        `json:"categoryLevel,omitempty"`
	SubCategories []Category `json:"subCategories,omitempty"`
}

type Region struct {
	RegionID       int      `json:"regionId"`
	RegionCode     string   `json:"regionCode"`
	RegionName     string   `json:"regionName"`
	RegionLevel    int      `json:"regionLevel"`
	ParentRegionID *int     `json:"parentRegionId,omitempty"`
	SubRegions     []Region `json:"subRegions,omitempty"`
}

type ImageGroup struct {
	ImageTypeCode string   `json:"imageTypeCode"`
	ImageURLs     []string `json:"imageUrls"`
}

type PluDetails struct {
	ProductOptionTypeCode string            `json:"productOptionTypeCode"`
	Plu                   []string          `json:"plu"`
	PluHash               map[string]string `json:"pluHash"`
}
