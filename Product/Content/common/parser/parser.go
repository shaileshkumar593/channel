package parser

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"math"
	"net/http"
	"strconv"
	"strings"
	"swallow-channel/Product/Availabilty/inventory"
	"swallow-channel/Product/Availabilty/price"
	"swallow-channel/Product/Content/common/guid"
	"swallow-channel/Product/transport/request"
)

func AvailabilitySyncHandler(c *gin.Context) {

	logger, _ := c.MustGet("logger").(*zap.Logger)
	logger.Info("Request received in AvailabilitySyncHandler")

	// Retrieve the unmarshalled NotifyRequest struct from the context
	syncReq, exists := c.Get("syncReq")
	if !exists {
		logger.Error("syncReq not found in context")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "SyncPriceInventories not found in context"})
		return
	}

	// Type assertion to SyncPriceInventories
	syncRequest, ok := syncReq.(request.SyncPriceInventories)
	if !ok {
		logger.Error("Failed to assert SyncPriceInventories type")
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Extract [][]request.InventoryDetail from syncRequest
	var inventoryDetails [][]request.InventoryDetail
	for _, eachInventory := range syncRequest.Data {
		inventoryDetails = append(inventoryDetails, eachInventory.VariantInventories)
	}

	// Map SyncPriceInventories to InventoryBody
	inventorySyncBody, priceSyncBody := PriceInventoryMapper(c, inventoryDetails)

	c.Set("inventorySyncBody", inventorySyncBody)
	c.Set("priceSyncBody", priceSyncBody)
}

// PriceInventoryMapper parses incoming products and maps them to SyncInventoryBody and PriceBody
func PriceInventoryMapper(c *gin.Context, products [][]request.InventoryDetail) ([]inventory.SyncInventoryBody, []price.PriceBody) {
	var inventoryBodies []inventory.SyncInventoryBody
	var priceBodies []price.PriceBody
	logger, _ := c.MustGet("logger").(*zap.Logger)

	logger.Info("Request received in PriceInventoryMapper")

	for _, productArray := range products {
		for _, product := range productArray {
			var syncInventoryNodes []inventory.SyncInventoryNode
			var priceNodes []price.PriceNode
			supplierOptionId := ""
			dateType := ""
			sequenceID := ""
			// Determine DateType based on InventoryTypeCode
			switch product.InventoryTypeCode {
			case "ROUND", "SCHEDULE":
				dateType = "DATE_REQUIRED"
			case "NORMAL", "UN_LIMITED":
				dateType = "DATE_NOT_REQUIRED"
			}

			switch product.InventoryTypeCode {
			case "ROUND":
				for _, currentInventory := range product.VariantScheduleInventories {
					for _, roundInventory := range currentInventory.VariantRoundInventories {
						sequenceID, _ = guid.GetSequenceID()
						supplierOptionId = strings.Join([]string{
							strconv.Itoa(int(product.ProductID)),
							strconv.Itoa(int(product.ProductVersion)),
							strconv.Itoa(int(product.VariantID)),
							currentInventory.Date,
							roundInventory.Time,
						}, "|")

						syncInventoryNodes = append(syncInventoryNodes, inventory.SyncInventoryNode{
							Date:     currentInventory.Date,
							Quantity: roundInventory.Quantity,
						})

						priceNodes = append(priceNodes, price.PriceNode{
							Date:      currentInventory.Date,
							SalePrice: product.Price.SalePrice,
							CostPrice: product.Price.CostPrice * 0.03,
						})
					}
				}
			case "SCHEDULE":
				for _, currentInventory := range product.VariantScheduleInventories {
					sequenceID, _ = guid.GetSequenceID()
					supplierOptionId = strings.Join([]string{
						strconv.Itoa(int(product.ProductID)),
						strconv.Itoa(int(product.ProductVersion)),
						strconv.Itoa(int(product.VariantID)),
						currentInventory.Date,
					}, "|")

					syncInventoryNodes = append(syncInventoryNodes, inventory.SyncInventoryNode{
						Date:     currentInventory.Date,
						Quantity: currentInventory.Quantity,
					})

					priceNodes = append(priceNodes, price.PriceNode{
						Date:      currentInventory.Date,
						SalePrice: product.Price.SalePrice,
						CostPrice: product.Price.CostPrice * 0.03,
					})
				}
			case "NORMAL", "UN_LIMITED":
				sequenceID, _ = guid.GetSequenceID()
				supplierOptionId = strings.Join([]string{
					strconv.Itoa(int(product.ProductID)),
					strconv.Itoa(int(product.ProductVersion)),
					strconv.Itoa(int(product.VariantID)),
				}, "|")

				quantity := product.Quantity
				if product.InventoryTypeCode == "UN_LIMITED" {
					quantity = math.MaxInt64
				}

				syncInventoryNodes = append(syncInventoryNodes, inventory.SyncInventoryNode{
					Quantity: quantity,
				})

				priceNodes = append(priceNodes, price.PriceNode{
					SalePrice: product.Price.SalePrice,
					CostPrice: product.Price.CostPrice * 0.03,
				})
			}
			if len(syncInventoryNodes) > 0 {
				inventoryBodies = append(inventoryBodies, inventory.SyncInventoryBody{
					SequenceId:       sequenceID,
					SupplierOptionId: supplierOptionId,
					DateType:         dateType, // Use the determined DateType
					Inventorys:       syncInventoryNodes,
				})
			}
			if len(priceNodes) > 0 {
				priceBodies = append(priceBodies, price.PriceBody{
					SequenceId:       sequenceID,
					SupplierOptionId: supplierOptionId,
					DateType:         dateType, // Use the determined DateType
					Prices:           priceNodes,
				})
			}
		}
	}
	return inventoryBodies, priceBodies
}
