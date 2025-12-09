package response

// ReturnCodeInfo holds the return code, message, and optional description
type ReturnCodeInfo struct {
	ResultCode    string
	ResultMessage string
	Description   string
}

// SupplierReturnCodeMap is a map of return codes to their corresponding messages and descriptions
var SupplierReturnCodeMap = map[string]ReturnCodeInfo{
	// Successful
	"0000": {"0000", "Operation succeeded", ""},

	// Account / system related
	"0001": {"0001", "Message parsing failed", ""},
	"0002": {"0002", "Wrong Signature", ""},
	"0003": {"0003", "Incorrect supplier account information", ""},

	// Order related
	"1001":      {"1001", "Product PLU does not exist / error", ""},
	"1002":      {"1002", "The product has been removed", ""},
	"1003":      {"1003", "Inventory shortage", ""},
	"1004":      {"1004", "Purchase restriction", "For example, you have already booked. One mobile number could only book one ticket in a day"},
	"1005":      {"1005", "Missing information", "For example, lack of traveler’s information, reservation additional information, and the delivery information"},
	"1006":      {"1006", "Information error", "For example, information of the passenger, booking additional information, delivery information and other errors"},
	"1007":      {"1007", "Product price does not exist", ""},
	"1008":      {"1008", "Account balance is not enough", ""},
	"1009":      {"1009", "Date error", "For example, the travel date is wrong"},
	"1010":      {"1010", "Unable to be a group", ""},
	"1100-1199": {"1100-1199", "Self-definition", "Please explain the reason for the failure in this field."},

	// Order preOrderCancel related
	"2001":      {"2001", "The order number does not exist", ""},
	"2002":      {"2002", "The order has been used", ""},
	"2003":      {"2003", "The order is expired and non-refundable", ""},
	"2004":      {"2004", "Canceled quantity is incorrect", ""},
	"2005":      {"2005", "This product is non-refundable", "Support for preOrderCancel, some products are unable to be cancelled"},
	"2006":      {"2006", "channel does not support preOrderCancel", "channel’s system does not support preOrderCancel, the return code could be used after confirming with Trip"},
	"2007":      {"2007", "The order has not been paid", ""},
	"2100-2199": {"2100-2199", "Self-definition", "Please explain the reason for the failure in this field."},

	// Order Refund related
	"3001":      {"3001", "The order number does not exist", ""},
	"3002":      {"3002", "The order refuses to refund", ""},
	"3100-3199": {"3100-3199", "Self-definition", "Please explain the reason for the failure in this field."},

	// Related to order inquiry
	"4001":      {"4001", "The order number does not exist", ""},
	"4100-4199": {"4100-4199", "Self-definition", "Please explain the reason for the failure in this field."},

	// voucher sent related
	"5001":      {"5001", "The order number does not exist", ""},
	"5002":      {"5002", "The maximum number of retries has been exceeded", ""},
	"5003":      {"5003", "Does not support resending", ""},
	"5100-5199": {"5100-5199", "Self-definition", "Please explain the reason for the failure in this field."},

	// Order modify related
	"6001":      {"6001", "The order number does not exist", ""},
	"6002":      {"6002", "Missing information", "Specific missing information"},
	"6003":      {"6003", "Information error", "Specific error information"},
	"6004":      {"6004", "Target date error", ""},
	"6005":      {"6005", "Doesn't support modification", ""},
	"6100-6199": {"6100-6199", "Self-definition", "Please explain the reason for the failure in this field."},

	// channel balance query related
	"7001":      {"7001", "The supplier account does not exist", ""},
	"7100-7199": {"7100-7199", "Customized error codes", "Please explain the detailed reason for the failure in the header resultMessage field."},
}

// TripReturnCodeMap holds the return code and message for Trip.com's interface
type TripReturnCodeMap struct {
	ReturnCode    string
	ReturnMessage string
}

// TripReturnCodes is a map of return codes to their corresponding messages
var TripReturnCodes = map[string]TripReturnCodeMap{
	// Successful
	"0000": {"0000", "success"},

	// Account / system related
	"0001": {"0001", "channel account is empty"},
	"0002": {"0002", "The signature is incorrect"},
	"0003": {"0003", "Message parsing failed"},
	"0004": {"0004", "Request method is empty"},
	"0005": {"0005", "Abnormal system processing"},
	"0006": {"0006", "Abnormal Request data"},
	"0007": {"0007", "High request frequency, try again later"},
	"0008": {"0008", "SequenceId exist"},

	// Order confirmation callback related
	"1001": {"1001", "Trip order number does not exist"},
	"1002": {"1002", "Non-initiated confirmation operation from trip"},

	// Confirmation of trip Cancellation callback related
	"2001": {"2001", "Trip order number does not exist"},
	"2002": {"2002", "Non-initiated confirmation operation from trip"},

	// Order Refund Confirmation callback related
	"3001": {"3001", "Trip order number does not exist"},
	"3002": {"3002", "Non-initiated confirmation operation from trip"},

	// Order travel notification callback related
	"4001": {"4001", "Trip order number does not exist"},

	// Order consumed notification callback related
	"5001": {"5001", "Trip order number does not exist"},

	// Order modify confirmation callback related
	"6001": {"6001", "The order number doesn't exist"},
	"6002": {"6002", "Non-initialized confirmation operation from trip"},
}

// TripAvailabilityReturnCodeMap holds the return code and message for Trip.com's Availability API
type TripAvailabilityReturnCodeMap struct {
	ReturnCode    string
	ReturnMessage string
}

// TripAvailabilityReturnCodes is a map of return codes to their corresponding messages
var TripAvailabilityReturnCodes = map[string]TripAvailabilityReturnCodeMap{
	// Successful
	"0000": {"0000", "success"},

	// Account / system related
	"0001": {"0001", "channel account is empty"},
	"0002": {"0002", "The signature is incorrect"},
	"0003": {"0003", "Message parsing failed"},
	"0004": {"0004", "Request method is empty"},
	"0005": {"0005", "Abnormal system processing"},
	"0006": {"0006", "Abnormal Request data"},
	"0007": {"0007", "High request frequency, try again later"},
	"0008": {"0008", "SequenceId exist"},

	// Resource price sync related
	"1001": {"1001", "Trip resource number doesn't exist/error"},
	"1002": {"1002", "Vendor plu doesn't exist/error"},
	"1003": {"1003", "Data Parameter Illegal"},

	// Resource inventory sync related
	"2001": {"2001", "Trip resource number doesn't exist/error"},
	"2002": {"2002", "Vendor plu doesn't exist/error"},
	"2003": {"2003", "Data Parameter Illegal"},
}

func addResponseHeader() {
	// Todo: Implement logic for adding these values based on response from channel's interface
}
