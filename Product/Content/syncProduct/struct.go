package syncProduct

// Product represents the main product information
type Product struct {
	SupplierProductID  string             `json:"supplierProductId" binding:"required,max=40"`
	Reference          string             `json:"reference"`
	ContractID         int64              `json:"contractId" binding:"required"`
	PrimaryLanguage    string             `json:"primaryLanguage" binding:"required,oneof=zh-CN zh-HK en-US ko-KR ja-JP th-TH"`
	Status             string             `json:"status" binding:"required,oneof=active inactive"`
	Category           []ProductCategory  `json:"category" binding:"required,dive"`
	Tags               []ProductTag       `json:"tags" binding:"dive"`
	Title              string             `json:"title" binding:"required,max=100"`
	Poi                []ProductPoi       `json:"poi" binding:"max=100,dive"`
	Destination        []Destination      `json:"destination" binding:"max=10,dive"`
	Departure          []Departure        `json:"departure" binding:"max=100,dive"`
	TicketInfo         TicketInfo         `json:"ticketInfo" binding:"required"`
	RedemptionInfo     RedemptionInfo     `json:"redemptionInfo" binding:"required"`
	ServiceLanguage    []ServiceLanguage  `json:"serviceLanguage" binding:"dive"`
	Gallery            []ProductImage     `json:"gallery" binding:"required,max=20,dive"`
	Inclusions         []string           `json:"inclusions" binding:"max=20"`
	Exclusions         []string           `json:"exclusions" binding:"max=20"`
	Highlight          []string           `json:"highlight" binding:"max=3"`
	Description        string             `json:"description" binding:"required,max=8000"`
	HowToUse           []string           `json:"howToUse" binding:"max=20"`
	AdditionalInfo     string             `json:"additionalInfo" binding:"max=4000"`
	Duration           TravelDuration     `json:"duration"`
	Itinerary          []Itinerary        `json:"itinerary" binding:"max=1,dive"`
	RawDescription     string             `json:"rawDescription" binding:"max=8000"`
	GuestInformation   GuestInformation   `json:"guestInformation" binding:"required"`
	BookingSettings    BookingSettings    `json:"bookingSettings" binding:"required"`
	CancellationPolicy CancellationPolicy `json:"cancellationPolicy" binding:"required"`
	TicketType         []TicketType       `json:"ticketType" binding:"required,max=10,dive"`
	Option             []ProductOption    `json:"option" binding:"max=4,dive"`
	MetaData           string             `json:"metaData" binding:"max=8000"`
	SyncStatus         string             `json:"sync_status" binding:"required,oneof=active inactive"`
}

// ProductCategory represents the category of the product
type ProductCategory struct {
	Code string `json:"code" binding:"required,oneof=ATTRACTION_TICKET SHOW_EVENT_TICKET MULTI_ATTRACTION_TICKETS CRUISE_TICKET DAY_TOUR HELICOPTER_TOURS HOT_AIR_BALLOON_RIDES PARACHUTING JUNGLE_ZIPLINING DIVING ROCK_CLIMBING WI_FI SPEEDBOATING SEAPLANE_RIDES SAILING TOUR_GUIDE BOAT_SPEEDBOAT_TICKETS AIRPORT_TRANSFERS POINT_TO_POINT_TRANSFER MEALS GOLF CYCLING OFF_ROADING CLASSES_COURSES SKIING PARAGLIDING CANOEING_KAYAKING SPA_TREATMENTS TRAVEL_PHOTO_SHOOTS SIGHTSEEING_BUS_RIDES SOUVENIRS"`
}

// ProductTag represents the tag of the product
type ProductTag struct {
	ID      string `json:"id" binding:"required,max=16"`
	TagName string `json:"tagName" binding:"required,max=128"`
}

// ProductPoi represents a point of interest
type ProductPoi struct {
	SupplierPOI   SupplierPOI `json:"supplierPOI"`
	GooglePlaceID string      `json:"googlePlaceId"`
}

// SupplierPOI represents the supplier's point of interest
type SupplierPOI struct {
	SupplierID      string                  `json:"supplierId" binding:"required,max=200"`
	MappingElements LocationMappingElements `json:"mappingElements" binding:"required"`
}

// LocationMappingElements represents the mapping elements for a location
type LocationMappingElements struct {
	Name          string  `json:"name" binding:"required,max=100"`
	AddressDetail string  `json:"addressDetail" binding:"required,max=100"`
	Latitude      float64 `json:"latitude" binding:"required"`
	Longitude     float64 `json:"longitude" binding:"required"`
}

// Destination represents a destination city
type Destination struct {
	SupplierDestination SupplierDestination `json:"supplierDestination"`
	GooglePlaceID       string              `json:"googlePlaceId"`
}

// SupplierDestination represents the supplier's destination city
type SupplierDestination struct {
	SupplierID      string                  `json:"supplierId" binding:"required,max=200"`
	MappingElements LocationMappingElements `json:"mappingElements" binding:"required"`
}

// Departure represents a departure city
type Departure struct {
	SupplierDeparture SupplierDeparture `json:"supplierDeparture"`
	GooglePlaceID     string            `json:"googlePlaceId"`
}

// SupplierDeparture represents the supplier's departure city
type SupplierDeparture struct {
	SupplierID      string                  `json:"supplierId" binding:"required,max=200"`
	MappingElements LocationMappingElements `json:"mappingElements" binding:"required"`
}

// TicketInfo represents ticket information
type TicketInfo struct {
	DeliveryMethods string `json:"deliveryMethods" binding:"required,oneof=DIGITAL PRINT VALID_ID"`
}

// RedemptionInfo represents ticket redemption information
type RedemptionInfo struct {
	RedemptionType     string               `json:"redemptionType" binding:"required,oneof=Direct_Entry Need_Ticket_Exchange Meet_at_Start_Point Pick_Up_Everyone"`
	RedemptionLocation []RedemptionLocation `json:"redemptionLocation" binding:"max=20,dive"`
}

// RedemptionLocation represents a redemption location
type RedemptionLocation struct {
	SupplierLocation SupplierLocation `json:"supplierLocation"`
	GooglePlaceID    string           `json:"googlePlaceId"`
}

// SupplierLocation represents the supplier's location
type SupplierLocation struct {
	SupplierID      string                  `json:"supplierId" binding:"required,max=200"`
	MappingElements LocationMappingElements `json:"mappingElements" binding:"required"`
}

// ServiceLanguage represents a service language
type ServiceLanguage struct {
	LanguageCode string `json:"languageCode" binding:"required,oneof=zh-CN zh-CAN en th id ms fil vi ko ja de fr es it ru pt"`
}

// ProductImage represents an image in the product gallery
type ProductImage struct {
	TripImageID string `json:"tripImageId" binding:"required"`
}

// TravelDuration represents the duration of the product
type TravelDuration struct {
	Unit  string `json:"unit" binding:"required,oneof=Day Hour Minute"`
	Value int    `json:"value" binding:"required"`
}

// Itinerary represents the itinerary information
type Itinerary struct {
	Start []ItineraryStart `json:"start" binding:"max=20,dive"`
	End   []ItineraryEnd   `json:"end" binding:"max=20,dive"`
	Days  []ItineraryDay   `json:"days" binding:"max=9,dive"`
}

// ItineraryStart represents the start information of the itinerary
type ItineraryStart struct {
	StartTime   string         `json:"startTime"`
	StartType   string         `json:"startType" binding:"required,oneof=Meet_at_Start_Point Pickup_Everyone"`
	Location    []ProductPoi   `json:"location" binding:"max=20,dive"`
	Duration    TravelDuration `json:"duration"`
	Description string         `json:"description" binding:"max=1000"`
}

// ItineraryEnd represents the end information of the itinerary
type ItineraryEnd struct {
	EndTime     string         `json:"endTime"`
	EndType     string         `json:"endType" binding:"required,oneof=End_on_the_Spot End_After_Return Drop_Off_Everyone"`
	Location    []ProductPoi   `json:"location" binding:"max=20,dive"`
	Duration    TravelDuration `json:"duration"`
	Description string         `json:"description" binding:"max=1000"`
}

// ItineraryDay represents a day's itinerary information
type ItineraryDay struct {
	DayNumber int                 `json:"dayNumber"`
	Items     []ItineraryActivity `json:"items" binding:"max=20,dive"`
}

// ItineraryActivity represents an activity in the itinerary
type ItineraryActivity struct {
	Time          string         `json:"time"`
	Location      []ProductPoi   `json:"location" binding:"max=20,dive"`
	Duration      TravelDuration `json:"duration"`
	FeeInclusions string         `json:"feeInclusions" binding:"required,oneof=Include Exclude Ticket_not_Required"`
	VisitType     string         `json:"visitType" binding:"required,oneof=View_Outside View_Inside View_from_Bus View_from_Cruise"`
	Description   string         `json:"description" binding:"max=1000"`
}

// ItineraryFood represents meal information in the itinerary
type ItineraryFood struct {
	Time          string         `json:"time"`
	MealType      string         `json:"mealType" binding:"required,oneof=Breakfast Lunch Dinner"`
	FeeInclusions string         `json:"feeInclusions" binding:"required,oneof=Include Exclude"`
	Location      []ProductPoi   `json:"location" binding:"max=1,dive"`
	Duration      TravelDuration `json:"duration"`
	Description   string         `json:"description" binding:"max=1000"`
}

// ItineraryAccommodation represents accommodation information in the itinerary
type ItineraryAccommodation struct {
	Location    ProductPoi     `json:"location"`
	Duration    TravelDuration `json:"duration"`
	Description string         `json:"description" binding:"max=1000"`
}

// GuestInformation represents guest information
type GuestInformation struct {
	RequiresGuestInfo bool        `json:"requiresGuestInfo"`
	Forms             []GuestForm `json:"forms" binding:"max=1,dive"`
}

// GuestForm represents a form for guest information
type GuestForm struct {
	FormName  string     `json:"formName" binding:"required"`
	FormType  string     `json:"formType" binding:"required,oneof=Default Custom"`
	FormItems []FormItem `json:"formItems" binding:"max=20,dive"`
}

// FormItem represents an item in the guest form
type FormItem struct {
	ItemID      string `json:"itemId" binding:"required,max=40"`
	DisplayName string `json:"displayName" binding:"required,max=100"`
	Required    bool   `json:"required"`
}

// BookingSettings represents the booking settings
type BookingSettings struct {
	AdvanceBooking AdvanceBooking `json:"advanceBooking" binding:"required"`
	BookingLimit   BookingLimit   `json:"bookingLimit" binding:"required"`
	Cancellation   Cancellation   `json:"preOrderCancel" binding:"required"`
}

// AdvanceBooking represents advance booking settings
type AdvanceBooking struct {
	MinAdvanceHours int `json:"minAdvanceHours" binding:"required"`
	MaxAdvanceHours int `json:"maxAdvanceHours" binding:"required"`
}

// BookingLimit represents booking limit settings
type BookingLimit struct {
	MinPax int `json:"minPax" binding:"required"`
	MaxPax int `json:"maxPax" binding:"required"`
}

// Cancellation represents preOrderCancel settings
type Cancellation struct {
	CancellationPolicyID string `json:"cancellationPolicyId" binding:"required"`
}

// CancellationPolicy represents preOrderCancel policy information
type CancellationPolicy struct {
	PolicyID    string `json:"policyId" binding:"required"`
	PolicyName  string `json:"policyName" binding:"required,max=100"`
	Description string `json:"description" binding:"max=1000"`
}

// TicketType represents the ticket type information
type TicketType struct {
	Code         string     `json:"code" binding:"required,oneof=Adult Child Senior Youth Infant Student Traveler Customized"`
	CustomCode   string     `json:"customCode,omitempty" binding:"max=20"`
	CustomName   string     `json:"customName,omitempty" binding:"max=30"`
	Restrictions CrowdLimit `json:"restrictions,omitempty"`
	Description  string     `json:"description,omitempty"`
}

// CrowdLimit represents the restrictions for the ticket type
type CrowdLimit struct {
	Description string `json:"description,omitempty"`
}

// ProductOption represents options or time slots
type ProductOption struct {
	OptionCode string `json:"optionCode" binding:"required,oneof=Option Time_Slot"`
}
