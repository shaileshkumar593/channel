package endpoints

import (
	"net/http"
	"swallow-channel/HealthProbe"
	"swallow-channel/Product/Availabilty/inventory"
	"swallow-channel/Product/Availabilty/price"
	"swallow-channel/Product/Content/image"
	"swallow-channel/Product/Content/middleware/rateLimitter"
	"swallow-channel/Product/Content/syncPackage"
	"swallow-channel/Product/Content/syncProduct"
	"swallow-channel/Product/Order/Balance"
	"swallow-channel/Product/Order/OrderCancellation"
	"swallow-channel/Product/Order/OrderCancellationConfirmation"
	"swallow-channel/Product/Order/PreOrderCancellation"
	"swallow-channel/Product/Order/PreOrderPayment"
	"swallow-channel/Product/Order/consumeNotify"
	"swallow-channel/Product/Order/handler"
	"swallow-channel/Product/Order/inquiry"
	"swallow-channel/Product/Order/preOrderCreation"
	"swallow-channel/Product/Order/preOrderPaymentConfirmation"

	"github.com/gin-gonic/gin"
)

func ServiceEndpoints(router *gin.Engine, rateLimiter *rateLimitter.RateLimiter) {

	router.Any("/health-check", HealthProbe.HealthCheckHandler)

	// Handle favicon request to avoid 404 errors
	router.GET("/favicon.ico", func(c *gin.Context) {
		c.String(http.StatusNoContent, "")
	})

	router.POST("/generate/credentials", handler.GenerateCredentialsHandler)

	// Create a router group for endpoints that need decryption and signature verification
	// Order Group
	incomingGroup := router.Group("/external")

	// Apply Decryption and Signature Verification middlewares to the group
	incomingGroup.Use(
	// middleware.IncomingMiddlewares(logger),
	)
	incomingGroup.POST("/", handler.UniversalOrderRequestHandler)
	// order confirmation group
	notifyGroup := router.Group("/out")
	notifyGroup.Use(
	//	middleware.OutgoingMiddlewares(logger, rateLimiter),
	)
	notifyGroup.POST("/notify", handler.UniversalNotifyRequestHandler)

	// availability sync group
	syncGroup := router.Group("/out/availability/")
	syncGroup.Use()
	syncGroup.POST("/sync", handler.UniversalAvailabilitySyncHandler)

	// content sync group

	contentGroup := router.Group("/out/content/")
	contentGroup.Use()
	contentGroup.POST("/sync", handler.UniversalContentSyncHandler)

	incomingGroup.POST("/create-preorder", preOrderCreation.CreatePreOrder)
	incomingGroup.POST("/preorder-payment", PreOrderPayment.PreOrderPayment)
	incomingGroup.POST("/preorder-preOrderCancel", PreOrderCancellation.PreOrderCancellation)
	incomingGroup.POST("/order-preOrderCancel", OrderCancellation.OrderCancellation)

	incomingGroup.POST("/query-order", inquiry.GetOrderDetails)
	incomingGroup.POST("/inquire-balance", Balance.GetBalanceByVendorID)

	// async update
	notifyGroup.POST("/preorder-payment-confirmation", preOrderPaymentConfirmation.PreOrderPaymentConfirmation)
	notifyGroup.POST("/order-preOrderCancel-confirmation", OrderCancellationConfirmation.ConfirmOrderCancellation)
	notifyGroup.POST("/consume-notify", consumeNotify.OrderConsume)

	// Availability API
	notifyGroup.POST("/sync-price", price.SyncPrice)
	notifyGroup.POST("/sync-inventory", inventory.SyncInventory)

	// Content API
	syncGroup.POST("/sync_package", syncPackage.PackageSyncToTrip)
	syncGroup.POST("/sync_product", syncProduct.SyncProductsToTrip)
	syncGroup.POST("/upload_image", image.SyncImageToTrip)

}
