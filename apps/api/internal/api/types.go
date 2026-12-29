package api

import (
	"encoding/json"
	"time"
)

// User is the signed-in login as /me and the login answer describe it.
type User struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenantId"`
	TenantName  string    `json:"tenantName"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Team        string    `json:"team"`
	EmployeeID  *string   `json:"employeeId"`
	ClientID    *string   `json:"clientId"`
	Kind        string    `json:"kind"`
	Roles       []RoleRef `json:"roles"`
	Permissions []string  `json:"permissions"`
	Modules     []string  `json:"modules"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Tenant struct {
	DeviceApproval bool    `json:"deviceApproval"`
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Slug           string  `json:"slug"`
	Street         string  `json:"street"`
	Zip            string  `json:"zip"`
	City           string  `json:"city"`
	Phone          string  `json:"phone"`
	Email          string  `json:"email"`
	TaxID          string  `json:"taxId"`
	IKNumber       string  `json:"ikNumber"`
	LogoURL        string  `json:"logoUrl"`
	OfficeAddress  string  `json:"officeAddress"`
	OfficeLat      float64 `json:"officeLat"`
	OfficeLng      float64 `json:"officeLng"`
	AccountHolder  string  `json:"accountHolder"`
	IBAN           string  `json:"iban"`
	BIC            string  `json:"bic"`
	BankName       string  `json:"bankName"`
	InvoiceFooter  string  `json:"invoiceFooter"`
	// PaymentTermDays is the days from issuing to the due date of a private
	// invoice, PayerPaymentTermDays the same for an invoice to a payer.
	PaymentTermDays      int `json:"paymentTermDays"`
	PayerPaymentTermDays int `json:"payerPaymentTermDays"`
	// Retention periods in years for care and billing records (#139).
	CareRecordRetentionYears    int `json:"careRecordRetentionYears"`
	BillingRecordRetentionYears int `json:"billingRecordRetentionYears"`
	// FullTimeWeeklyHours decides whether an employee without the honorary or
	// minijob flag counts as full time or part time.
	FullTimeWeeklyHours float64 `json:"fullTimeWeeklyHours"`
	// The day of the year by which carried-over vacation must be taken.
	VacationCarryoverCutoffMonth int `json:"vacationCarryoverCutoffMonth"`
	VacationCarryoverCutoffDay   int `json:"vacationCarryoverCutoffDay"`
}

type Payer struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	IKNumber string `json:"ikNumber"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Street   string `json:"street"`
	Zip      string `json:"zip"`
	City     string `json:"city"`
	Active   bool   `json:"active"`
}

// ServiceType carries the price valid on the requested day plus the next
// scheduled price change, if any.
type ServiceType struct {
	ID             string  `json:"id"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	PriceCents     int     `json:"priceCents"`
	ValidFrom      string  `json:"validFrom"`
	NextPriceCents *int    `json:"nextPriceCents,omitempty"`
	NextValidFrom  *string `json:"nextValidFrom,omitempty"`
	Unit           string  `json:"unit"`
	Active         bool    `json:"active"`
	// BillingUnit is "minutes" or "per_visit" (a flat amount per visit).
	BillingUnit string `json:"billingUnit"`
	// AddonServiceTypeID names the flat service every billed visit triggers.
	AddonServiceTypeID   *string `json:"addonServiceTypeId,omitempty"`
	AddonServiceTypeName *string `json:"addonServiceTypeName,omitempty"`
}

type Qualification struct {
	Name       string  `json:"name"`
	ValidUntil *string `json:"validUntil,omitempty"`
}

type Contact struct {
	Name       string `json:"name"`
	Relation   string `json:"relation"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	Street     string `json:"street"`
	Zip        string `json:"zip"`
	City       string `json:"city"`
	Authorized bool   `json:"authorized"`
}

type VisitContact struct {
	Name       string `json:"name"`
	Relation   string `json:"relation"`
	Phone      string `json:"phone"`
	Authorized bool   `json:"authorized"`
}

type Employee struct {
	ID                  string  `json:"id"`
	FirstName           string  `json:"firstName"`
	LastName            string  `json:"lastName"`
	Email               string  `json:"email"`
	Phone               string  `json:"phone"`
	EmploymentType      string  `json:"employmentType"`
	Honorary            bool    `json:"honorary"`
	Minijob             bool    `json:"minijob"`
	WeeklyHours         float64 `json:"weeklyHours"`
	VacationDays        float64 `json:"vacationDays"`
	VacationEntitlement float64 `json:"vacationEntitlement"`
	VacationCarryover   float64 `json:"vacationCarryover"`
	VacationUsed        float64 `json:"vacationUsed"`
	VacationRemaining   float64 `json:"vacationRemaining"`
	// VacationCarryoverLapsing are the carried-over days not taken (or reserved) by the cutoff;
	// VacationCarryoverLapsed says the cutoff has passed and they no longer count.
	VacationCarryoverLapsing float64         `json:"vacationCarryoverLapsing"`
	VacationCarryoverLapsed  bool            `json:"vacationCarryoverLapsed"`
	VacationCarryoverExpires string          `json:"vacationCarryoverExpires"`
	Qualifications           []Qualification `json:"qualifications"`
	Team                     string          `json:"team"`
	Location                 string          `json:"location"`
	HomeAddress              string          `json:"homeAddress"`
	HomeLat                  float64         `json:"homeLat"`
	HomeLng                  float64         `json:"homeLng"`
	StartDate                time.Time       `json:"startDate"`
	ExitDate                 *time.Time      `json:"exitDate"`
	ContractEnd              *time.Time      `json:"contractEnd"`
	// UnavailableWeekdays (1 = Monday to 7 = Sunday), PlanningNote and MaxWeeklyHours
	// tell the planning board when the carer cannot be planned and how much she may work.
	UnavailableWeekdays []int    `json:"unavailableWeekdays"`
	PlanningNote        string   `json:"planningNote"`
	MaxWeeklyHours      *float64 `json:"maxWeeklyHours"`
	// CurrentWage is only set for callers with verguetung.lesen: the wage valid
	// today, or null without one. Everyone else gets no key at all.
	CurrentWage json.RawMessage `json:"currentWage,omitempty"`
	// Personnel is only set for callers with personalakte.lesen.
	Personnel *Personnel `json:"personnel,omitempty"`
	// ContractDecisions are the answers to the question about the fixed term,
	// newest first; only the detail page loads them.
	ContractDecisions []ContractDecision `json:"contractDecisions,omitempty"`
	// DocumentReminders are the resubmissions due within 60 days or overdue, with kind
	// and date only. MissingProofs name the kinds of proof a flag of the employee calls for.
	DocumentReminders []DocumentReminder `json:"documentReminders,omitempty"`
	MissingProofs     []string           `json:"missingProofs,omitempty"`
	Active            bool               `json:"active"`
	ArchivedAt        *time.Time         `json:"archivedAt"`
	AnonymizedAt      *time.Time         `json:"anonymizedAt"`
	TargetHours       float64            `json:"targetHours"`
	PlannedHours      float64            `json:"plannedHours"`
	ActualHours       float64            `json:"actualHours"`
	Utilization       float64            `json:"utilization"`
}

type Client struct {
	ID                   string     `json:"id"`
	FirstName            string     `json:"firstName"`
	LastName             string     `json:"lastName"`
	BirthDate            time.Time  `json:"birthDate"`
	CareLevel            int        `json:"careLevel"`
	CareLevelSince       *time.Time `json:"careLevelSince,omitempty"`
	Street               string     `json:"street"`
	Zip                  string     `json:"zip"`
	City                 string     `json:"city"`
	Lat                  float64    `json:"lat"`
	Lng                  float64    `json:"lng"`
	Phone                string     `json:"phone"`
	Email                string     `json:"email"`
	PayerID              *string    `json:"payerId,omitempty"`
	PayerName            string     `json:"payerName"`
	BillingMode          string     `json:"billingMode"`
	AssignmentSigned     bool       `json:"assignmentSigned"`
	AssignmentValidFrom  *time.Time `json:"assignmentValidFrom,omitempty"`
	AssignmentValidUntil *time.Time `json:"assignmentValidUntil,omitempty"`
	// BudgetCents and VerhinderungBudgetCents are the client's own amounts;
	// null follows the tenant's and the legal amounts.
	BudgetCents             *int `json:"budgetCents"`
	VerhinderungBudgetCents *int `json:"verhinderungBudgetCents"`
	// ReliefInUse says whether the client uses the Entlastungsbetrag for this
	// service; null while not recorded. ReliefEntitlementCents is the monthly
	// entitlement today, 0 without a care level.
	ReliefInUse            *bool      `json:"reliefInUse"`
	ReliefEntitlementCents int        `json:"reliefEntitlementCents"`
	Status                 string     `json:"status"`
	StartDate              time.Time  `json:"startDate"`
	EndDate                *time.Time `json:"endDate,omitempty"`
	Notes                  string     `json:"notes"`
	CareHints              string     `json:"careHints,omitempty"`
	Contacts               []Contact  `json:"contacts"`
	InsuranceNumber        string     `json:"insuranceNumber"`
	// Identifier is the office's own free text ("Kennung"); empty for the
	// client's own login.
	Identifier string `json:"identifier"`
	// BudgetUsedCents is the amount of completed visits not billed yet,
	// BudgetPercent its share of the available Entlastungsbetrag.
	BudgetUsedCents      int           `json:"budgetUsedCents"`
	BudgetRemainingCents int           `json:"budgetRemainingCents"`
	BudgetPercent        float64       `json:"budgetPercent"`
	Budget               *ClientBudget `json:"budget,omitempty"`
	PlannedHours         float64       `json:"plannedHours"`
	ActualHours          float64       `json:"actualHours"`
	ArchivedAt           *time.Time    `json:"archivedAt"`
	AnonymizedAt         *time.Time    `json:"anonymizedAt"`
	// Wishes about a substitute; hidden from logins that may not edit clients.
	SubstituteWanted     *bool    `json:"substituteWanted,omitempty"`
	PreferredEmployeeIDs []string `json:"preferredEmployeeIds,omitempty"`
	ExcludedEmployeeIDs  []string `json:"excludedEmployeeIds,omitempty"`
	// CareDemand is how often and how long the client is cared for; null while
	// neither is recorded.
	CareDemand *CareDemand `json:"careDemand"`
	// CareSlots are the slots ("Einsatz 1" to "Einsatz 4") the care demand
	// consists of, by position; careDemand is the demand of the first.
	CareSlots []CareSlot `json:"careSlots"`
	// HasPhoto says whether the client has a photo; PhotoVersion changes with
	// every new photo, so the app can cache by it. A client's own login sees
	// neither.
	HasPhoto     bool   `json:"hasPhoto"`
	PhotoVersion string `json:"photoVersion,omitempty"`
	// ClientIntake is the Erstgespräch. It is nil, and so absent from the JSON,
	// for the client's own login.
	*ClientIntake
}

// PatternFields is the pattern of a series as the API shows it: the weekdays
// of a weekly one, the kind and interval of a daily one, the weekday's
// position in the month of a monthly one, and whether holidays are skipped.
// Fields of the other patterns are empty or 0. A daily or monthly series
// keeps a weekday for readers that only know the old field.
type PatternFields struct {
	Pattern      string `json:"pattern"`
	Weekdays     []int  `json:"weekdays"`
	DailyKind    string `json:"dailyKind"`
	IntervalDays int    `json:"intervalDays"`
	MonthOrdinal int    `json:"monthOrdinal"`
	SkipHolidays bool   `json:"skipHolidays"`
}

type Assignment struct {
	ID            string `json:"id"`
	ClientID      string `json:"clientId"`
	ClientName    string `json:"clientName"`
	EmployeeID    string `json:"employeeId"`
	EmployeeName  string `json:"employeeName"`
	ServiceTypeID string `json:"serviceTypeId"`
	ServiceName   string `json:"serviceName"`
	Weekday       int    `json:"weekday"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
	ValidFrom     string `json:"validFrom"`
	ValidTo       string `json:"validTo"`
	Active        bool   `json:"active"`
	Notes         string `json:"notes"`
	// IntervalWeeks is 1 for a weekly series and 2 for one that runs every
	// second week, counted from AnchorWeek (a Monday, empty when weekly).
	IntervalWeeks int    `json:"intervalWeeks"`
	AnchorWeek    string `json:"anchorWeek"`
	PatternFields
	// StaffingPairID is shared by the two series of a double staffing. The
	// partner is the other carer; PartnerMissing marks a running series whose
	// second seat is open.
	StaffingPairID      *string `json:"staffingPairId"`
	PartnerEmployeeID   *string `json:"partnerEmployeeId"`
	PartnerEmployeeName *string `json:"partnerEmployeeName"`
	PartnerMissing      bool    `json:"partnerMissing"`
	// CareSlotID is the slot of the client's care demand the series belongs
	// to; null when it belongs to none.
	CareSlotID *string `json:"careSlotId"`
}

type ScheduleEmployee struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Team           string  `json:"team"`
	EmploymentType string  `json:"employmentType"`
	WeeklyHours    float64 `json:"weeklyHours"`
	Color          string  `json:"color"`
}

type ScheduleAssignment struct {
	ID            string `json:"id"`
	ClientID      string `json:"clientId"`
	ClientName    string `json:"clientName"`
	EmployeeID    string `json:"employeeId"`
	ServiceTypeID string `json:"serviceTypeId"`
	ServiceName   string `json:"serviceName"`
	Weekday       int    `json:"weekday"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
	Status        string `json:"status"`
	Notes         string `json:"notes"`
	ValidFrom     string `json:"validFrom"`
	ValidTo       string `json:"validTo"`
	IntervalWeeks int    `json:"intervalWeeks"`
	AnchorWeek    string `json:"anchorWeek"`
	PatternFields
	// The staffing pair of the series, as on Assignment.
	StaffingPairID      *string `json:"staffingPairId"`
	PartnerEmployeeID   *string `json:"partnerEmployeeId"`
	PartnerEmployeeName *string `json:"partnerEmployeeName"`
	PartnerMissing      bool    `json:"partnerMissing"`
	// VisitID and PublishState describe the visit this series produces in the
	// requested week; the employee is the effective one after a substitution.
	VisitID  string `json:"visitId"`
	TeamHint string `json:"teamHint,omitempty"`
	// ReplanReason is "holiday" for an unplanned visit on a holiday the
	// series skips; the office has to resolve it. Absent while the visit
	// is binding.
	ReplanReason       string  `json:"replanReason,omitempty"`
	PublishState       string  `json:"publishState"`
	OriginalEmployeeID *string `json:"originalEmployeeId,omitempty"`
	// NeedsSubstitute marks a planned visit on a day after its employee's exit.
	NeedsSubstitute bool `json:"needsSubstitute"`
	// What the office needs to inform the client about a substitute: their
	// phone, whether their app login can receive a notice and whether the office
	// already marked them informed.
	ClientPhone    string `json:"clientPhone"`
	ClientHasApp   bool   `json:"clientHasApp"`
	ClientInformed bool   `json:"clientInformed"`
}

// ExitPlanning summarizes what setting or moving an exit date did to the
// employee's planning.
type ExitPlanning struct {
	SeriesEnded             int `json:"seriesEnded"`
	VisitsNeedingSubstitute int `json:"visitsNeedingSubstitute"`
}

type ScheduleResponse struct {
	WeekStart   string               `json:"weekStart"`
	Employees   []ScheduleEmployee   `json:"employees"`
	Assignments []ScheduleAssignment `json:"assignments"`
	// Publication is there for a caller who may publish the week.
	Publication *SchedulePublication `json:"publication,omitempty"`
	// UnplannedCount is the number of unplanned visits in the week.
	UnplannedCount int `json:"unplannedCount"`
}

type UtilizationItem struct {
	EmployeeID     string  `json:"employeeId"`
	Name           string  `json:"name"`
	Team           string  `json:"team"`
	Location       string  `json:"location"`
	EmploymentType string  `json:"employmentType"`
	TargetHours    float64 `json:"targetHours"`
	PlannedHours   float64 `json:"plannedHours"`
	ActualHours    float64 `json:"actualHours"`
	PlanPercent    float64 `json:"planPercent"`
	Utilization    float64 `json:"utilization"`
	Variance       float64 `json:"variance"`
	Status         string  `json:"status"`
}

type UtilizationResponse struct {
	// Month is the first and To the last month the figures sum up; they are equal for a single month.
	Month        string            `json:"month"`
	To           string            `json:"to"`
	Items        []UtilizationItem `json:"items"`
	TotalTarget  float64           `json:"totalTarget"`
	TotalPlanned float64           `json:"totalPlanned"`
	TotalActual  float64           `json:"totalActual"`
	Average      float64           `json:"average"`
	// Teams and Locations are the filter options available to the caller.
	Teams        []string  `json:"teams"`
	Locations    []string  `json:"locations"`
	CalculatedAt time.Time `json:"calculatedAt"`
}

// TwoWeeksWeek names one week of the pair by its Monday and ISO calendar week.
type TwoWeeksWeek struct {
	Start   string `json:"start"`
	ISOWeek int    `json:"isoWeek"`
}

// WeekHours are the target, planned and worked hours of one carer in one week.
type WeekHours struct {
	TargetHours  float64 `json:"targetHours"`
	PlannedHours float64 `json:"plannedHours"`
	ActualHours  float64 `json:"actualHours"`
}

// TwoWeeksItem is one carer with week A and week B side by side.
type TwoWeeksItem struct {
	EmployeeID        string    `json:"employeeId"`
	Name              string    `json:"name"`
	Team              string    `json:"team"`
	Location          string    `json:"location"`
	EmploymentType    string    `json:"employmentType"`
	A                 WeekHours `json:"a"`
	B                 WeekHours `json:"b"`
	PlannedDifference float64   `json:"plannedDifference"`
	Uneven            bool      `json:"uneven"`
}

// TwoWeeksTotals sum the filtered carers; Uneven counts those flagged as unevenly distributed.
type TwoWeeksTotals struct {
	A      WeekHours `json:"a"`
	B      WeekHours `json:"b"`
	Uneven int       `json:"uneven"`
}

type TwoWeeksResponse struct {
	WeekA  TwoWeeksWeek   `json:"weekA"`
	WeekB  TwoWeeksWeek   `json:"weekB"`
	Items  []TwoWeeksItem `json:"items"`
	Totals TwoWeeksTotals `json:"totals"`
	// Teams and Locations are the filter options available to the caller.
	Teams     []string `json:"teams"`
	Locations []string `json:"locations"`
}

// UtilizationVisit is one visit behind an employee's monthly numbers.
type UtilizationVisit struct {
	ID           string    `json:"id"`
	ClientName   string    `json:"clientName"`
	ServiceName  string    `json:"serviceName"`
	PlannedStart time.Time `json:"plannedStart"`
	PlannedEnd   time.Time `json:"plannedEnd"`
	Status       string    `json:"status"`
	PlannedHours float64   `json:"plannedHours"`
	ActualHours  float64   `json:"actualHours"`
}

// UtilizationDetail is the drilldown of one employee: visits and absences of the month.
type UtilizationDetail struct {
	EmployeeID string             `json:"employeeId"`
	Name       string             `json:"name"`
	Month      string             `json:"month"`
	Visits     []UtilizationVisit `json:"visits"`
	Absences   []Absence          `json:"absences"`
}

type Absence struct {
	ID           string  `json:"id"`
	EmployeeID   string  `json:"employeeId"`
	EmployeeName string  `json:"employeeName"`
	Type         string  `json:"type"`
	StartDate    string  `json:"startDate"`
	EndDate      string  `json:"endDate"`
	Days         float64 `json:"days"`
	Status       string  `json:"status"`
	Note         string  `json:"note"`
	RequestedAt  string  `json:"requestedAt"`
}

type Invoice struct {
	ID            string     `json:"id"`
	Number        string     `json:"number"`
	ClientID      string     `json:"clientId"`
	ClientName    string     `json:"clientName"`
	PayerID       *string    `json:"payerId,omitempty"`
	PayerName     string     `json:"payerName"`
	PeriodStart   string     `json:"periodStart"`
	PeriodEnd     string     `json:"periodEnd"`
	Status        string     `json:"status"`
	SubtotalCents int        `json:"subtotalCents"`
	TotalCents    int        `json:"totalCents"`
	IssuedAt      *time.Time `json:"issuedAt,omitempty"`
	DueDate       *string    `json:"dueDate,omitempty"`
	// OriginalDueDate is the date the invoice was issued with, set once the
	// office moved the payment date.
	OriginalDueDate *string       `json:"originalDueDate,omitempty"`
	PaidAt          *time.Time    `json:"paidAt,omitempty"`
	Notes           string        `json:"notes"`
	Lines           []InvoiceLine `json:"lines,omitempty"`
	// DunningBlock is the Mahnsperre, with its reason only for staff.
	DunningBlock *DunningBlock `json:"dunningBlock,omitempty"`
	// UnsignedVisitCount counts the billed visits the client did not sign.
	UnsignedVisitCount int `json:"unsignedVisitCount"`
	PaidCents          int `json:"paidCents"`
	CutCents           int `json:"cutCents"`
	// CarriedCents is the part moved onto the next invoice (Übertrag).
	CarriedCents int `json:"carriedCents"`
	OpenCents    int `json:"openCents"`
	// PaymentState is open, partial, paid or carried for invoices that are owed.
	PaymentState string           `json:"paymentState,omitempty"`
	Payments     []InvoicePayment `json:"payments,omitempty"`
	// SplitFromInvoiceID is the payer invoice whose uncovered part this
	// private invoice bills; SplitInvoiceID is that private invoice.
	SplitFromInvoiceID *string `json:"splitFromInvoiceId,omitempty"`
	SplitInvoiceID     *string `json:"splitInvoiceId,omitempty"`
	SplitInvoiceNumber *string `json:"splitInvoiceNumber,omitempty"`
	// Documents are the PDFs frozen at issue time, with their checksums.
	Documents []InvoiceDocument `json:"documents,omitempty"`
	// ContractBasis is the Vertragsgrundlage the invoice names, set on the
	// detail only.
	ContractBasis []string `json:"contractBasis,omitempty"`
}

type InvoiceLine struct {
	ID              string `json:"id"`
	Description     string `json:"description"`
	QuantityMinutes int    `json:"quantityMinutes"`
	// Quantity is the count of a flat line, such as visits billed with an
	// Anfahrtspauschale; absent on lines by time.
	Quantity       *int `json:"quantity,omitempty"`
	UnitPriceCents int  `json:"unitPriceCents"`
	AmountCents    int  `json:"amountCents"`
	LineNo         int  `json:"lineNo"`
	// Carryover marks a line that carries the rest of an earlier invoice.
	Carryover bool `json:"carryover,omitempty"`
}

type Visit struct {
	ID           string `json:"id"`
	ClientID     string `json:"clientId"`
	ClientName   string `json:"clientName"`
	ClientStreet string `json:"clientStreet"`
	ClientZip    string `json:"clientZip"`
	ClientCity   string `json:"clientCity"`
	ClientPhone  string `json:"clientPhone"`
	// ClientHasPhoto and ClientPhotoVersion say whether the app may show the
	// client's photo on the visit card and which one to fetch. Field staff get
	// them for their own published visits only, a client's own login never.
	ClientHasPhoto     bool       `json:"clientHasPhoto"`
	ClientPhotoVersion string     `json:"clientPhotoVersion,omitempty"`
	EmployeeID         string     `json:"employeeId"`
	EmployeeName       string     `json:"employeeName"`
	ServiceTypeID      string     `json:"serviceTypeId"`
	ServiceName        string     `json:"serviceName"`
	PlannedStart       time.Time  `json:"plannedStart"`
	PlannedEnd         time.Time  `json:"plannedEnd"`
	ActualStart        *time.Time `json:"actualStart,omitempty"`
	ActualEnd          *time.Time `json:"actualEnd,omitempty"`
	Status             string     `json:"status"`
	PriceCents         int        `json:"priceCents"`
	Notes              string     `json:"notes"`
	SignatureData      string     `json:"signatureData,omitempty"`
	PhotoURLs          []string   `json:"photoUrls"`
	VoiceNoteURL       string     `json:"voiceNoteUrl"`
	InvoiceID          *string    `json:"invoiceId,omitempty"`
	TeamHint           string     `json:"teamHint,omitempty"`
	// NotesBy and NotesAt say who wrote the Besonderheit of the carer (Notes)
	// and when; TeamHintBy and TeamHintAt the same for the Besonderheit of the
	// office (TeamHint). Rows from before the change carry the text only.
	NotesBy    string     `json:"notesBy,omitempty"`
	NotesAt    *time.Time `json:"notesAt,omitempty"`
	TeamHintBy string     `json:"teamHintBy,omitempty"`
	TeamHintAt *time.Time `json:"teamHintAt,omitempty"`
	// ReviewedAt and ReviewedBy say when and by whom the team lead reviewed the
	// visit in the day review; until then the carer may still change the
	// Besonderheit.
	ReviewedAt *time.Time `json:"reviewedAt,omitempty"`
	ReviewedBy string     `json:"reviewedBy,omitempty"`
	// ReplanReason is "holiday" while the visit is unplanned: a series visit on a
	// holiday the office has not resolved yet. Field staff and clients never get it.
	ReplanReason string `json:"replanReason,omitempty"`
	// PublishState is "draft", "published" or "changed" (edited since publishing).
	PublishState         string  `json:"publishState"`
	OriginalEmployeeID   *string `json:"originalEmployeeId,omitempty"`
	OriginalEmployeeName *string `json:"originalEmployeeName,omitempty"`
	// A started or finished visit whose check-in or check-out carried no GPS
	// position; the time was still recorded.
	StartPositionMissing bool `json:"startPositionMissing"`
	EndPositionMissing   bool `json:"endPositionMissing"`
	// Why the office cancelled the visit or marked it missed, and whether a
	// cancellation came at short notice, which makes the visit an outage.
	StatusReason string `json:"statusReason"`
	ShortNotice  bool   `json:"shortNotice"`
	// When a cancellation reached the service and who made it: "client",
	// "service", or "absence" for a visit suspended by a planned absence.
	CancelledAt *time.Time `json:"cancelledAt,omitempty"`
	CancelledBy string     `json:"cancelledBy"`
	// Why the office set the actual times; empty when check-in and check-out did.
	CorrectionReason string `json:"correctionReason"`
	// The office entered the visit after the fact; nobody planned it.
	ManualEntry bool `json:"manualEntry"`
	// Why the visit ran more than 30 minutes over or under its plan, written at
	// check-out; apart from the optional report in Notes.
	DeviationComment string `json:"deviationComment"`
	// When the visit was signed and where: "carer_device" at check-out,
	// "client_app" in the client's own app; empty while unsigned.
	SignedAt        *time.Time `json:"signedAt,omitempty"`
	SignatureSource string     `json:"signatureSource"`
	// PublishedAt is when the visit was last published; nil for a draft.
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	// ClientInformedAt is when the office noted that a client without app
	// access was told about a substitute; nil until then.
	ClientInformedAt *time.Time `json:"clientInformedAt,omitempty"`
	// ClientHasApp reports whether the client's login can receive a notice.
	ClientHasApp bool `json:"clientHasApp"`
	// StaffingPairKey is shared by the visits of a double staffing, one per
	// carer. Partner is the other carer, null while the seat is open;
	// PartnerMissing marks a live visit of a pair whose second seat is open.
	StaffingPairKey   *string       `json:"staffingPairKey"`
	Partner           *VisitPartner `json:"partner"`
	PartnerMissing    bool          `json:"partnerMissing"`
	partnerFirstName  string
	employeeFirstName string
	employeeTeam      string
	careHints         string
	clientContacts    []VisitContact
	intake            VisitIntake
}

// VisitIntake is the part of the client's Erstgespräch the field app shows
// before a visit starts. It goes to the carer of a published visit only, with
// the same rules as the client hints. The GP, the outpatient service, the
// referral, the kind of insurance and the invoice e-mail never leave the office.
type VisitIntake struct {
	Directions  string   `json:"directions,omitempty"`
	Tasks       []string `json:"tasks,omitempty"`
	TasksNote   string   `json:"tasksNote,omitempty"`
	Agreements  string   `json:"agreements,omitempty"`
	HealthNotes []string `json:"healthNotes,omitempty"`
	HealthNote  string   `json:"healthNote,omitempty"`
}

type Trip struct {
	ID             string  `json:"id"`
	EmployeeID     string  `json:"employeeId"`
	EmployeeName   string  `json:"employeeName"`
	TripDate       string  `json:"tripDate"`
	FromLabel      string  `json:"fromLabel"`
	ToLabel        string  `json:"toLabel"`
	DistanceKm     float64 `json:"distanceKm"`
	DistanceSource string  `json:"distanceSource"`
	RateCents      int     `json:"rateCents"`
	AmountCents    int     `json:"amountCents"`
	Status         string  `json:"status"`
	StatementID    *string `json:"statementId,omitempty"`
	// Kind is "travel" for a trip derived from check-in and check-out and
	// "shopping" for one the carer entered on the visit VisitID.
	Kind       string `json:"kind"`
	CompanyCar bool   `json:"companyCar"`
	VisitID    string `json:"visitId"`
}

type TravelStatement struct {
	ID           string `json:"id"`
	EmployeeID   string `json:"employeeId"`
	EmployeeName string `json:"employeeName"`
	PeriodStart  string `json:"periodStart"`
	PeriodEnd    string `json:"periodEnd"`
	// Supplement marks a statement of trips that arrived after the month's
	// first statement was submitted.
	Supplement  bool    `json:"supplement"`
	TotalKm     float64 `json:"totalKm"`
	TotalCents  int     `json:"totalCents"`
	Status      string  `json:"status"`
	SubmittedAt *string `json:"submittedAt,omitempty"`
	ApprovedAt  *string `json:"approvedAt,omitempty"`
	Note        string  `json:"note"`
	Team        string  `json:"team"`
	// SignatureState is "not_required" until the statement is approved, then
	// "open" until the employee signs and "signed" after. The image itself
	// is never part of the statement, only of its PDF.
	SignatureState string  `json:"signatureState"`
	SignedAt       *string `json:"signedAt,omitempty"`
}

type Dashboard struct {
	Month              string           `json:"month"`
	ActiveClients      int              `json:"activeClients"`
	ActiveEmployees    int              `json:"activeEmployees"`
	PlannedHours       float64          `json:"plannedHours"`
	ActualHours        float64          `json:"actualHours"`
	AverageUtilization float64          `json:"averageUtilization"`
	OpenInvoices       int              `json:"openInvoices"`
	OpenInvoiceCents   int              `json:"openInvoiceCents"`
	PendingAbsences    int              `json:"pendingAbsences"`
	BudgetWarnings     []BudgetWarning  `json:"budgetWarnings"`
	TodayVisits        int              `json:"todayVisits"`
	RunningVisits      int              `json:"runningVisits"`
	AbsentToday        int              `json:"absentToday"`
	AbsentEmployees    []AbsentEmployee `json:"absentEmployees"`
	RevenueCents       int              `json:"revenueCents"`
	// Teams and Locations are the filter options; empty for field staff.
	Teams        []string  `json:"teams"`
	Locations    []string  `json:"locations"`
	CalculatedAt time.Time `json:"calculatedAt"`
}

// AbsentEmployee is someone with an approved absence today; Type is vacation, sick or other.
type AbsentEmployee struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// BudgetWarning compares completed, unbilled visits (UsedCents) with the
// Entlastungsbetrag available today (BudgetCents).
type BudgetWarning struct {
	ClientID    string  `json:"clientId"`
	ClientName  string  `json:"clientName"`
	BudgetCents int     `json:"budgetCents"`
	UsedCents   int     `json:"usedCents"`
	Percent     float64 `json:"percent"`
}
