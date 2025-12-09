package syncPackage

type Package struct {
	SupplierProductID string    `json:"supplierProductId" binding:"required,max=40"`
	OptionList        []Options `json:"optionList" binding:"required,dive"`
}

type Options struct {
	Option            []OptionDetail    `json:"option" binding:"required,dive,unique=OptionCode"`
	OptionStatus      string            `json:"optionStatus" binding:"required,oneof=active inactive"`
	OptionDescription string            `json:"optionDescription" binding:"omitempty,max=200"`
	BookingCutOffTime BookingCutOffTime `json:"bookingCutOffTime" binding:"required"`
	BookingQuestions  []BookingQuestion `json:"bookingQuestions" binding:"max=20,dive"`
	Unit              []Unit            `json:"unit" binding:"required,dive"`
}

type OptionDetail struct {
	OptionCode string `json:"optionCode" binding:"required,oneof=Options Time_Slot"`
	ValueCode  string `json:"valueCode" binding:"required,max=40"`
	ValueName  string `json:"valueName" binding:"required,max=40"`
}

type BookingCutOffTime struct {
	DayBeforeVisitDate string `json:"dayBeforeVisitDate" binding:"required"`
	Time               string `json:"time" binding:"required"`
}

type BookingQuestion struct {
	Code           string        `json:"code" binding:"required,max=200"`
	Name           string        `json:"name" binding:"required,max=50"`
	AnswerType     string        `json:"answerType" binding:"required,oneof=Single_Selection Free_Text"`
	AllowedAnswers AllowedAnswer `json:"allowedAnswers" binding:"required"`
	Description    string        `json:"description" binding:"omitempty"`
}

type AllowedAnswer struct {
	Code string `json:"code" binding:"required,max=200"`
	Name string `json:"name" binding:"required,max=100"`
}

type Unit struct {
	PLU            string      `json:"PLU" binding:"required,max=80"`
	Reference      string      `json:"reference" binding:"omitempty"`
	TicketTypeCode string      `json:"ticketTypeCode" binding:"required,oneof=Adult Child Senior Youth Infant Student Traveler Customized"`
	CustomCode     string      `json:"customCode" binding:"omitempty,max=20"`
	Restrictions   Restriction `json:"restrictions" binding:"required"`
	Currency       Currency    `json:"currency" binding:"required"`
}

type Restriction struct {
	MinUnits          string `json:"minUnits" binding:"required"`
	MaxUnits          string `json:"maxUnits" binding:"required"`
	UnitPax           string `json:"unitPax" binding:"required"`
	CompanionRequired string `json:"companionRequired" binding:"required,oneof=Not_Required Required"`
}

type Currency struct {
	NetPriceCurrency    string `json:"netPriceCurrency" binding:"required"`
	RetailPriceCurrency string `json:"retailPriceCurrency" binding:"required"`
}
