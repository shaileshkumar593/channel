package utils

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"swallow-channel/Product/transport/response"
)

func GetAndAssertBody[T any](c *gin.Context, key string) (T, error) {
	var result T
	// Retrieve the value from the context
	value, exists := c.Get(key)
	if !exists {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error.",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return result, fmt.Errorf("data not found")
	}

	// Perform type assertion
	typedValue, ok := value.(T)
	if !ok {
		failedResponse := response.TripErrorResponse{
			Header: response.ResultHeader{
				ResultCode:    "1104",
				ResultMessage: "Internal Server Error.",
			},
		}
		c.AbortWithStatusJSON(http.StatusOK, failedResponse)
		return result, fmt.Errorf("type assertion failed")
	}

	return typedValue, nil
}
