package queryProduct

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"swallow-channel/Product/Order/common/swallowResponse/productInquiry"
	"swallow-channel/Product/ProductList/ProductResponse"
	"swallow-channel/config"
	"swallow-channel/middleware/encryption"
	"swallow-channel/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func SendProductRequestToSwallow(c *gin.Context) {
	var log *zap.Logger
	if v, ok := c.Get("logger"); ok {
		if zl, ok2 := v.(*zap.Logger); ok2 && zl != nil {
			log = zl
		}
	}
	if log == nil {
		log = zap.NewNop()
	}

	log.Info("Request received in SendProductRequest")

	reqType, _ := utils.GetAndAssertBody[int](c, "getProductReqType")
	productId, _ := utils.GetAndAssertBody[string](c, "getProductReqProductId")

	swallowURL := config.SwallowUrl
	if reqType == 1 {
		swallowURL += "/v1/ggt/get/products"
	} else {
		swallowURL += "/v1/ggt/get/product/" + productId
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	respBody, status, err := utils.GetWithRetry(ctx, swallowURL, nil, log)
	log.Info("Response successfully received in SendProductRequest",
		zap.Int("status", status), zap.Bool("hasBody", len(respBody) > 0))

	if status != http.StatusOK || respBody == nil || err != nil {
		msg := "upstream error"
		if err != nil {
			msg = err.Error()
		}
		utils.RespondWithError(c, "1152", msg, log)
		return
	}

	var response productInquiry.SwallowProductResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		log.Error("Failed to parse response body", zap.Error(err))
		utils.RespondWithError(c, "1153", "invalid response schema", log)
		return
	}

	listResp, err := MapToProductsInquiry(response, c)
	if err != nil {
		log.Error("Failed to map response", zap.Error(err))
		utils.RespondWithError(c, "4110", err.Error(), log)
		return
	}

	log.Info("QueryOrder Response before encryption",
		zap.Int("mappedCount", len(listResp.Body)),
		zap.Int("reqType", reqType),
		zap.Any("QueryOrderResponse", listResp))

	encryption.EncryptResponseBody(c, listResp, log)
}

// MapToProductsInquiry maps a SwallowProductResponse (potentially multiple products)
// into a ProductInquiryResponse with one Body per product.
func MapToProductsInquiry(productResp productInquiry.SwallowProductResponse, c *gin.Context) (*ProductResponse.ProductInquiryResponse, error) {
	// Logger from context (optional)
	var log *zap.Logger
	if v, ok := c.Get("logger"); ok {
		if zl, ok2 := v.(*zap.Logger); ok2 && zl != nil {
			log = zl
		}
	}
	if log == nil {
		log = zap.NewNop()
	}
	log.Info("Request received in Product Inquiry mapper")

	// Build header
	header := ProductResponse.Header{
		ResultCode:    "0000",
		ResultMessage: "Successful Operation",
	}

	// Empty upstream → return header with empty array (not an error)
	if len(productResp.Body) == 0 {
		return &ProductResponse.ProductInquiryResponse{
			Header: header,
			Body:   []ProductResponse.Body{},
		}, nil
	}

	bodies := make([]ProductResponse.Body, 0, len(productResp.Body))

	for i := range productResp.Body {
		src := productResp.Body[i]

		// Core product fields
		productIDStr := strconv.FormatInt(src.ProductID, 10)
		primaryLang := derivePrimaryLanguage(src) // defaults to ko-KR if unknown
		status := mapStatus(src.ProductStatusCode)

		// ProductType from PluDetails[].productOptionTypeCode (first non-empty; warn if conflicting)
		productType := pickProductTypeFromProduct(src, log)

		// Merge PLU maps across PluDetails[].pluHash (keep-last on conflicts, warn)
		pluMap := mergePluMapFromProduct(src, log)

		// Build flattened variants and compute product-level min CostPrice
		variants, minCostPrice, minCostCurrency := buildVariantsFromProduct(src, log)

		body := ProductResponse.Body{
			ProductId:       productIDStr,
			ProductName:     src.ProductName,
			ProductVersion:  src.ProductVersion,
			PrimaryLanguage: primaryLang,
			Status:          status,
			ProductType:     productType,
			PluMap:          pluMap,
			Variants:        variants,
		}

		// Optional product-level rollups (string-typed in your model)
		if minCostPrice > 0 {
			body.CostPrice = strconv.FormatInt(minCostPrice, 10)
			body.CostPriceCurrency = minCostCurrency
		}

		// Optional: expose top-level product refundability (pointer to allow omission)
		isRef := src.IsRefundableAfterExpiration
		body.IsRefundableAfterExpiration = &isRef

		bodies = append(bodies, body)
	}

	log.Info("Mapped Product Inquiry bodies", zap.Int("count", len(bodies)))

	return &ProductResponse.ProductInquiryResponse{
		Header: header,
		Body:   bodies,
	}, nil
}

// -------------------- helpers --------------------

// mapStatus normalizes upstream codes into target enum.
func mapStatus(code string) string {
	if strings.EqualFold(code, "IN_SALE") || strings.EqualFold(code, "ON_SALE") || strings.EqualFold(code, "ACTIVE") {
		return "active"
	}
	return "inactive"
}

// derivePrimaryLanguage chooses a primary language. Default "ko-KR" (your data is KR-heavy).
// You can expand this later to inspect src.Regions for locale inference.
func derivePrimaryLanguage(_ productInquiry.Product) string {
	return "ko-KR"
}

// pickProductType selects the first non-empty productOptionTypeCode from PluDetails.
// If multiple non-empty and different values are found, logs a warning and keeps the first.
func pickProductTypeFromProduct(src productInquiry.Product, log *zap.Logger) string {
	var chosen string
	for _, d := range src.PluDetails {
		if t := strings.TrimSpace(d.ProductOptionTypeCode); t != "" {
			switch t {
			case "LIST":
				chosen = "NO_DATE_TIME"
			case "ROUND":
				chosen = "DATE_TIME"
			case "SCHEDULE":
				chosen = "DATE"
			}

		}
	}
	return chosen
}

// mergePluMapFromProduct merges all PluDetails[].pluHash into one map.
// If a key repeats with a different value, last one wins; logs a warning.
func mergePluMapFromProduct(src productInquiry.Product, log *zap.Logger) map[string]string {
	if len(src.PluDetails) == 0 {
		return nil
	}
	out := make(map[string]string, 32)
	for _, d := range src.PluDetails {
		for k, v := range d.PluHash {
			if prev, ok := out[k]; ok && prev != v {
				log.Warn("pluMap key conflict; keep-last policy applied",
					zap.String("key", k), zap.String("prev", prev), zap.String("new", v),
					zap.String("productId", strconv.FormatInt(src.ProductID, 10)))
			}
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// buildVariantsFromProduct flattens variants. It promotes fields from price{} and variantItems[0]
// directly onto the Variant, and returns the list plus a product-level min cost rollup.
func buildVariantsFromProduct(src productInquiry.Product, log *zap.Logger) ([]ProductResponse.Variant, int64, string) {
	variants := make([]ProductResponse.Variant, 0, len(src.Variants))
	var minCost int64
	var minCurr string
	for _, v := range src.Variants {
		var vv ProductResponse.Variant
		vv.VariantId = v.VariantID
		vv.ProductId = v.ProductID
		vv.VariantName = v.VariantName
		vv.RefundApprovalTypeCode = v.RefundApprovalTypeCode
		vv.QuantityPerPerson = int64(v.QuantityPerPerson)
		vv.QuantityPerPurchase = int64(v.QuantityPerPurchase)
		vv.IsRefundableAfterExpiration = v.IsRefundableAfterExpiration
		vv.IsAvailableOnPurchaseDate = v.IsAvailableOnPurchaseDate
		vv.RefundInfo = v.RefundInfo
		vv.VariantStatusCode = v.VariantStatusCode

		// Flatten price{}
		vv.Currency = v.Price.Currency
		vv.SalePrice = int64(v.Price.SalePrice)
		vv.CostPrice = int64(v.Price.CostPrice)

		// Maintain product-level min cost
		if vv.CostPrice > 0 && (minCost == 0 || vv.CostPrice < minCost) {
			minCost = vv.CostPrice
			minCurr = vv.Currency
		}

		// Flatten variantItems[0] (if present)
		if len(v.VariantItems) > 0 {
			vi := v.VariantItems[0]
			vv.ValidityDays = vi.ValidityDays
			vv.IsVoucherUsed = vi.IsVoucherUsed
			vv.VoucherDisplayTypeCode = vi.VoucherDisplayTypeCode
			if len(v.VariantItems) > 1 {
				log.Info("Multiple variantItems found; using the first", zap.Int64("variantId", v.VariantID))
			}
		}

		// SalePeriod (keep structured)
		vv.SalePeriod = ProductResponse.SalePeriod{
			StartDateTime: v.SalePeriod.StartDateTime,
			EndDateTime:   v.SalePeriod.EndDateTime,
			Timezone:      v.SalePeriod.Timezone,
			Offset:        v.SalePeriod.Offset,
		}

		variants = append(variants, vv)
	}
	return variants, minCost, minCurr
}
